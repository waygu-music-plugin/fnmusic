package fnmusic

import (
	"context"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/desktop"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
)

func (h *Home) disconnect() {
	h.connectionGen++
	gen, ctx := h.connectionGen, h.scope
	h.resetConnectionDialog()
	if h.runtime != nil {
		go func() {
			err := h.runtime.Disconnect(context.Background())
			h.postResult(ctx, func() {
				if gen != h.connectionGen {
					return
				}
				if err != nil {
					h.connectionError.Set(err.Error())
				}
				h.publishConnection()
				h.ResetNavigation(Route{Page: PageLibrary})
				h.host.Invalidate()
			})
		}()
	}
}

func displayAddress(cfg connectionConfig) string {
	addr := strings.TrimSpace(cfg.Address)
	if cfg.Mode == backend.ModeFNConnect {
		return "FN ID " + addr
	}
	if strings.Contains(addr, "://") {
		return strings.TrimRight(addr, "/")
	}
	if cfg.HTTPS {
		return "https://" + addr
	}
	return "http://" + addr
}

func splitScheme(addr string, https bool) (string, bool) {
	addr = strings.TrimSpace(addr)
	lower := strings.ToLower(addr)
	switch {
	case strings.HasPrefix(lower, "https://"):
		return strings.TrimRight(addr[len("https://"):], "/"), true
	case strings.HasPrefix(lower, "http://"):
		return strings.TrimRight(addr[len("http://"):], "/"), false
	default:
		return strings.TrimRight(addr, "/"), https
	}
}

func (h *Home) openConnection() {
	if h == nil || h.state == nil || h.runtime == nil {
		return
	}
	if h.connectionBusy.Get() && h.runtime != nil {
		_ = h.runtime.Cancel(context.Background())
	}
	cfg := h.runtime.Config()
	h.connectionGen++
	address, https := splitScheme(cfg.Address, cfg.HTTPS)
	h.formMode = cfg.Mode
	if h.formMode == backend.ModeAddress && strings.TrimSpace(cfg.Address) == "" {
		h.formMode = backend.ModeFNConnect
	}
	h.formAddress, h.formUser, h.formCode = address, cfg.Username, cfg.AccessCode
	h.formHTTPS, h.formPassword = https, ""
	h.connectionError.Set("")
	h.connectionBusy.Set(false)
	h.connectionOpen.Set(true)
	h.host.OpenSettings()
}

func (h *Home) submitConnection() {
	if h.connectionBusy.Get() {
		return
	}
	address := strings.TrimSpace(h.formAddress)
	user := strings.TrimSpace(h.formUser)
	if address == "" || user == "" {
		what := "FN ID"
		if h.formMode != backend.ModeFNConnect {
			what = "服务器地址"
		}
		h.connectionError.Set("请填写" + what + "和用户名")
		return
	}
	if h.runtime == nil {
		h.connectionError.Set("平台未初始化")
		return
	}
	cfg := h.runtime.Config()
	cfg.Address, cfg.Username, cfg.Mode, cfg.HTTPS, cfg.AccessCode = address, user, h.formMode, h.formHTTPS, strings.TrimSpace(h.formCode)
	if h.formPassword != "" {
		cfg.PassHash = backend.HashPassword(h.formPassword)
	}
	if address == "" || user == "" || (h.formPassword == "" && cfg.PassHash == "") {
		h.connectionError.Set("请填写完整的连接信息和密码")
		return
	}
	h.connectionBusy.Set(true)
	h.connectionError.Set("")
	h.connectionGen++
	gen, ctx := h.connectionGen, h.scope
	go func() {
		err := h.runtime.Connect(ctx, cfg)
		h.postResult(ctx, func() {
			if gen != h.connectionGen {
				return
			}
			h.connectionBusy.Set(false)
			h.publishConnection()
			if err != nil {
				h.connectionError.Set(err.Error())
				return
			}
			h.connectionOpen.Set(false)
			h.formPassword, h.formCode = "", ""
			h.host.Invalidate()
		})
	}()
}

func (h *Home) resetConnectionDialog() {
	if h.connectionOpen == nil {
		return
	}
	h.connectionOpen.Set(false)
	h.connectionBusy.Set(false)
	h.connectionError.Set("")
}

func (h *Home) connectionDialog() {
	ui.DialogBase(h.connectionOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.35)))
		panel.Key("fnmusic-connection-dialog").Style(
			s.Width(380), s.Padding(24), s.Radius(18), s.Gap(14),
			s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 24, Blur: 60, Spread: -12, Color: s.RGBA(0, 0, 0, .4)}),
			ui.Animate(&ui.Transition{Animation: ui.Snappy}),
			s.Enter(s.Scale(.94)), s.Exit(s.Scale(.96)),
		)
		mode, scheme := ui.NewSignal(0), ui.NewSignal(0)
		if h.formMode != backend.ModeFNConnect {
			mode.Set(1)
		}
		if h.formHTTPS {
			scheme.Set(1)
		}
		address, user := ui.NewSignal(h.formAddress), ui.NewSignal(h.formUser)
		password, code := ui.NewSignal(h.formPassword), ui.NewSignal(h.formCode)
		submit := func() {
			h.formAddress, h.formUser = address.Get(), user.Get()
			h.formPassword, h.formCode = password.Get(), code.Get()
			h.submitConnection()
		}
		ui.Text("连接飞牛音乐").Style(s.FontSize(17), s.FontWeight(700))
		ui.Text(func() string {
			if mode.Get() == 0 {
				return "输入 FN ID，在家里或外出都能连接；账号是 NAS 上飞牛音乐的账号"
			}
			return "填写飞牛音乐的地址（IP 或域名，可带端口）与 NAS 上飞牛音乐的账号"
		}).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4), s.Margin(-8, 0, 0, 0))
		desktop.Segmented(mode, "FN ID", "地址").OnChange(func() {
			h.formMode = backend.ModeFNConnect
			if mode.Get() != 0 {
				h.formMode = backend.ModeAddress
			}
			address.Set("")
			h.connectionError.Set("")
		})
		field := func(key, label, hint string, value *ui.Signal[string], secret bool) {
			ui.Column().Key("fnmusic-dialog-" + key).Style(s.Gap(5)).Children(func() {
				ui.Text(label).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				input := ui.TextInput(value).Placeholder(hint).Password(secret).OnSubmit(submit)
				input.Element.Label(label).Key("fnmusic-dialog-" + key + "-input").Style(s.FontSize(14))
				if key == "address" {
					input.AutoFocus()
				}
			})
		}
		ui.Show(func() bool { return mode.Get() != 0 }, func() {
			ui.Column().Key("fnmusic-dialog-protocol").Style(s.Gap(5)).Children(func() {
				ui.Text("协议").Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				desktop.Segmented(scheme, "HTTP", "HTTPS").OnChange(func() {
					h.formHTTPS = scheme.Get() == 1
					h.connectionError.Set("")
				})
			})
			field("address", "服务器地址", "例如 192.168.1.10:5666 或 nas.example.com", address, false)
		}, func() {
			field("address", "FN ID", "例如 mynas01", address, false)
		})
		field("user", "用户名", "飞牛音乐账号", user, false)
		field("password", "密码", "连接时填写密码", password, true)
		field("code", "访问码（可选）", "NAS 开启访问码时填写", code, true)
		ui.Show(func() bool { return h.connectionError.Get() != "" }, func() {
			ui.Text(h.connectionError).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
		})
		ui.Row().Style(s.Gap(10), s.Justify(s.End), s.Margin(4, 0, 0, 0)).Children(func() {
			actionPill("fnmusic-dialog-cancel", nil, "取消", false).
				AccessDisabled(h.connectionBusy).OnClick(func() { h.connectionOpen.Set(false) })
			ui.DynamicOn(h.connectionBusy.Get, func(busy bool) {
				label := "连接"
				if busy {
					label = "正在连接…"
				}
				actionPill("fnmusic-dialog-submit", iconServer, label, true).
					AccessDisabled(h.connectionBusy).OnClick(submit)
			})
		})
	})
}

func (h *Home) connectionPage() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
		ui.Text("连接飞牛音乐").Style(s.FontSize(20), s.FontWeight(700))
		ui.Text("播放飞牛 NAS 上的音乐库、歌单和喜欢的歌曲").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Text("支持 FN ID 与局域网地址；MP3、FLAC 直接播放，其他格式由 NAS 转码").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

		if err := h.state.Error(); err != nil {
			ui.Text(err.Error()).Style(s.FontSize(12.5), s.TextColor(s.Palette.Accent))
		}
		actionPill("open-fnmusic-settings", iconServer, "打开设置并连接", true).OnClick(func() {
			h.host.OpenSettings()
		})
	})
}

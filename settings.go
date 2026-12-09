package fnmusic

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) Settings() {
	c := ui.Current()
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	t := *c.Theme()
	c.Root().Style(s.Background(t.Background))
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24, 28, 32, 28), s.Gap(8)).Children(func() {
		ui.Text("飞牛音乐").Style(s.FontSize(12), s.FontWeight(600), s.TextColor(t.TextMuted), s.Margin(14, 4, 4, 4))
		ui.Column().Style(s.Radius(12), s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border)).Dividers(s.Rule{Width: 1, Color: t.Border}).Children(func() {
			ui.DynamicOn(h.connection.Get, func(connection connectionView) {
				var cfg connectionConfig
				if h.runtime != nil {
					cfg = h.runtime.Config()
				}
				ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
						name := "未连接"
						desc := "连接后可播放飞牛音乐库、歌单和喜欢的歌曲"
						if connection.connected {
							name = cfg.Username
							if name == "" {
								name = "飞牛音乐"
							}
							desc = "已连接 · " + displayAddress(cfg)
						}
						if err := h.state.Error(); err != nil {
							desc = "连接失败：" + err.Error()
						}
						ui.Text(name).Style(s.FontSize(13.5), s.FontWeight(500))
						ui.Text(desc).Style(s.FontSize(12), s.TextColor(t.TextMuted))
					})
					label := "连接…"
					if connection.connected {
						label = "重新连接…"
					}
					actionPill("fnmusic-connection-open", iconServer, label, true).OnClick(func() {
						h.openConnection()
					})
					if connection.connected {
						actionPill("fnmusic-disconnect", iconSignOut, "断开", false).OnClick(func() {
							h.disconnect()
						})
					}
				})
				if connection.connected {
					h.transcodeSettings(t)
				}
			})
			h.replayGainSettings(t)
		})
		h.desktopSettings()
	})
	h.connectionDialog()
}

func (h *Home) transcodeSettings(t ui.Theme) {
	if h.runtime == nil {
		return
	}
	transcode := h.runtime.Transcode()
	mode, bitrate := ui.NewSignal(transcode.Mode), transcode.Bitrate
	ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text("转码策略").Style(s.FontSize(13.5), s.FontWeight(500))
			ui.Text("自动模式只转换播放器不支持的格式").Style(s.FontSize(12), s.TextColor(t.TextMuted))
		})
		labels := []string{"自动转码", "仅原始格式", "始终转码"}
		chosen := labels[0]
		if mode.Get() == transcodeNative {
			chosen = labels[1]
		} else if mode.Get() == transcodeAlways {
			chosen = labels[2]
		}
		choice := ui.NewSignal(chosen)
		ui.Select(choice, labels).Key("fnmusic-transcode-mode").Label("转码策略").Style(s.Width(150)).OnChange(func() {
			m := transcodeAuto
			if choice.Get() == labels[1] {
				m = transcodeNative
			} else if choice.Get() == labels[2] {
				m = transcodeAlways
			}
			mode.Set(m)
			h.runtime.SetTranscode(transcodeSettings{Mode: m, Bitrate: h.runtime.Transcode().Bitrate})
		})
	})
	ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text("转码码率").Style(s.FontSize(13.5), s.FontWeight(500))
			ui.Text("仅服务端转码时生效").Style(s.FontSize(12), s.TextColor(t.TextMuted))
		})
		values := h.runtime.TranscodeBitrates()
		labels := make([]string, len(values))
		chosen := "自动"
		for i, v := range values {
			labels[i] = "自动"
			if v > 0 {
				labels[i] = fmt.Sprintf("%d kbps", v)
			}
			if v == bitrate {
				chosen = labels[i]
			}
		}
		choice := ui.NewSignal(chosen)
		ui.Select(choice, labels).Key("fnmusic-transcode-bitrate").Label("转码码率").Style(s.Width(150)).AccessDisabled(func() bool { return mode.Get() == transcodeNative }).OnChange(func() {
			for i, label := range labels {
				if label == choice.Get() {
					h.runtime.SetTranscode(transcodeSettings{Mode: mode.Get(), Bitrate: values[i]})
					break
				}
			}
		})
	})
}

// replayGainSettings changes the playback engine's album ReplayGain mode.
func (h *Home) replayGainSettings(t ui.Theme) {
	if h.runtime == nil {
		return
	}
	enabled := ui.NewSignal(h.runtime.AudioPreferences().ReplayGainMode == "album")
	ui.Row().Style(s.Padding(12, 16), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Text("音量均衡").Style(s.FontSize(13.5), s.FontWeight(500))
			ui.Text("MPV 按专辑 ReplayGain 标签调整音量；转码或缺少标签时可能无效").Style(s.FontSize(12), s.TextColor(t.TextMuted))
		})
		ui.Switch(enabled, "").Key("fnmusic-replay-gain").Label("启用音量均衡").OnChange(func() {
			h.runtime.SetReplayGain(enabled.Get())
			if host, ok := h.host.(pluginapi.AudioPreferenceServices); ok {
				host.AudioPreferencesChanged(h.runtime.AudioPreferences())
			}
		})
	})
}

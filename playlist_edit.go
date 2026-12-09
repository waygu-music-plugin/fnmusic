package fnmusic

import (
	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) RequestNewPlaylist(tracks []pluginapi.Track) {
	h.name, h.rename, h.delete, h.addTracks, h.addList = "", nil, nil, append([]pluginapi.Track(nil), tracks...), nil
	h.deleteOpen.Set(false)
	h.nameOpen.Set(true)
}

func (h *Home) RequestRename(pl pluginapi.Playlist) {
	h.name, h.rename, h.delete = pl.Name, &pl, nil
	h.deleteOpen.Set(false)
	h.nameOpen.Set(true)
}

func (h *Home) RequestDelete(pl pluginapi.Playlist) { h.delete = &pl; h.deleteOpen.Set(true) }

func (h *Home) RequestChangeCover(pl pluginapi.Playlist) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "选择歌单封面", Filters: []mygo.FileFilter{{Name: "图片", Extensions: []string{"png", "jpg", "jpeg", "webp", "gif"}}}})
	if err != nil || len(paths) == 0 {
		return
	}
	data, err := os.ReadFile(paths[0])
	if err != nil {
		h.host.Toast("读取封面失败")
		return
	}
	if len(data) > backend.MaxCoverBytes {
		h.host.Toast(backend.ErrBadCover.Error())
		return
	}
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		_, err := h.state.ChangePlaylistCover(ctx, pl, data)
		h.postCurrent(gen, func() {
			h.publishPlaylists()
			if err != nil {
				h.host.Toast(err.Error())
				return
			}
			if h.state != nil && h.state.Catalog() != nil {
				h.state.Catalog().Refresh(pl.ID)
			}
			h.host.Toast("已更换封面")

			h.host.Invalidate()
		})
	}()
}

func (h *Home) RequestAddTracks(pl pluginapi.Playlist, tracks []pluginapi.Track) {
	if h == nil || h.state == nil {
		return
	}
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		err := h.state.AddToPlaylist(ctx, pl, tracks)
		h.postCurrent(gen, func() {
			h.publishPlaylists()
			if err != nil {
				h.host.Toast("添加失败，请稍后再试")
			} else {
				h.state.Catalog().Refresh(pl.ID)
				h.host.Toast("已添加到歌单")
			}
		})
	}()
}

func (h *Home) RequestRemoveTrack(pl pluginapi.Playlist, tr pluginapi.Track) {
	if h == nil || h.state == nil {
		return
	}
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		err := h.state.RemoveFromPlaylist(ctx, pl, tr)
		h.postCurrent(gen, func() {
			h.publishPlaylists()
			if err != nil {
				h.host.Toast("移除失败，请稍后再试")
			} else {
				h.state.Catalog().Refresh(pl.ID)
				h.host.Toast("已从歌单移除")
			}
		})
	}()
}

func (h *Home) submitName() {
	name := strings.TrimSpace(h.name)
	if name == "" || h.state == nil {
		return
	}
	if h.rename != nil {
		pl := *h.rename
		h.rename = nil
		h.nameOpen.Set(false)
		gen, ctx := h.state.Generation(), h.scope
		go func() {
			err := h.state.RenamePlaylist(ctx, pl, name)
			h.postCurrent(gen, func() {
				h.publishPlaylists()
				if err != nil {
					h.host.Toast("重命名失败，请稍后再试")
				}
			})
		}()
		return
	}
	tracks, list := append([]pluginapi.Track(nil), h.addTracks...), h.addList
	h.nameOpen.Set(false)
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		pl, err := h.state.CreatePlaylist(ctx, name)
		h.postCurrent(gen, func() {
			h.publishPlaylists()
			if err != nil {
				h.host.Toast("创建歌单失败，请稍后再试")
				return
			}
			h.navigate(Route{Page: PagePlaylist, ID: pl.ID})
			if list != nil {
				h.RequestAddList(pl, list)
			} else if len(tracks) > 0 {
				h.RequestAddTracks(pl, tracks)
			}
		})
	}()
}

func (h *Home) confirmDelete() {
	if h.delete == nil {
		return
	}
	pl := *h.delete
	h.delete = nil
	h.deleteOpen.Set(false)
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		err := h.state.DeletePlaylist(ctx, pl)
		h.postCurrent(gen, func() {
			h.publishPlaylists()
			if err != nil {
				h.host.Toast("删除歌单失败，请稍后再试")
			} else {
				h.state.Catalog().Refresh(pl.ID)
				if h.route.ID == pl.ID {
					h.Open(Route{Page: PageLibrary})
					h.navigate(h.route)
				}
			}
		})
	}()
}

func (h *Home) dialogs() {
	frame := func(backdrop, panel ui.Element, key string, gap float32) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, .35)))
		panel.Key(key).Style(s.Width(360), s.Padding(24), s.Radius(18), s.Gap(gap),
			s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	}
	ui.DialogBase(h.nameOpen, func(backdrop, panel ui.Element) {
		frame(backdrop, panel, "fnmusic-playlist-name", 14)
		title := "新建歌单"
		if h.rename != nil {
			title = "重命名歌单"
		}
		ui.Text(title).Style(s.FontSize(17), s.FontWeight(700))
		name := ui.NewSignal(h.name)
		submit := func() { h.name = name.Get(); h.submitName() }
		input := ui.TextInput(name).Placeholder("歌单名称").OnSubmit(submit)
		input.Element.Key("fnmusic-playlist-name-input").Label("歌单名称").Style(s.FontSize(14)).AutoFocus()
		ui.Row().Style(s.Gap(10), s.Justify(s.End)).Children(func() {
			ui.Button("取消").Key("fnmusic-playlist-name-cancel").OnClick(func() { h.nameOpen.Set(false) })
			ui.PrimaryButton("确定").Key("fnmusic-playlist-name-ok").
				AccessDisabled(func() bool { return strings.TrimSpace(name.Get()) == "" }).OnClick(submit)
		})
	})
	ui.DialogBase(h.deleteOpen, func(backdrop, panel ui.Element) {
		if h.delete == nil {
			return
		}
		frame(backdrop, panel, "fnmusic-playlist-delete", 12)
		ui.Text("删除歌单").Style(s.FontSize(17), s.FontWeight(700))
		ui.Text("确定删除歌单“"+h.delete.Name+"”吗？删除后无法恢复。").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Gap(10), s.Justify(s.End)).Children(func() {
			ui.Button("取消").Key("fnmusic-delete-cancel").OnClick(func() { h.delete = nil; h.deleteOpen.Set(false) })
			ui.PrimaryButton("删除").Key("fnmusic-delete-ok").OnClick(h.confirmDelete)
		})
	})
}

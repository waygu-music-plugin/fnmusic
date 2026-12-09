package fnmusic

import (
	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/sdk/pluginapi"

	"github.com/egoist/mygo/ui"
)

func (h *Home) playlistMenu(m *ui.Menu, pl pluginapi.Playlist) {
	m.Item("重命名…").OnClick(func() {
		h.RequestRename(pl)
	})
	m.Item("更换封面…").OnClick(func() {
		h.RequestChangeCover(pl)
	})
	m.Separator()
	m.Item("删除歌单…").OnClick(func() {
		h.RequestDelete(pl)
	})
}

func (h *Home) trackMenu(m *ui.Menu, tr *pluginapi.Track, pid int64) {
	if tr == nil {
		return
	}
	m.Item("复制歌名").OnClick(func() {
		h.host.CopyText(tr.Name)
	})
	m.Item("复制歌名和歌手").OnClick(func() {
		h.host.CopyText(tr.Name + " - " + tr.ArtistNames())
	})
	if h.state == nil || !h.state.Connected() {
		return
	}

	if h.state.FolderViewEnabled() && tr.Ref != "" {
		m.Item("在文件夹中查看").OnClick(func() {
			h.locateTrack(tr)
		})
	}
	m.Separator()
	m.Submenu("添加到歌单", func(sub *ui.Menu) {
		sub.Item("新建歌单…").OnClick(func() {
			h.RequestNewPlaylist([]pluginapi.Track{*tr})
		})
		for _, pl := range h.state.personalPlaylists() {

			if pl.ID != pid {
				sub.Item(pl.Name).OnClick(func() {
					h.RequestAddTracks(pl, []pluginapi.Track{*tr})
				})
			}
		}
	})
	if pid == 0 && h.route.Page == PagePlaylist {
		pid = h.route.ID
	}
	if pid == backend.RecentID && h.route.Page == PagePlaylist {
		m.Item("从最近播放中移除").OnClick(func() {
			gen, ctx := h.state.Generation(), h.scope
			go func() {
				err := h.state.RemoveFromHistory(ctx, *tr)
				h.postCurrent(gen, func() {
					if err != nil {
						h.host.Toast("移除失败，请稍后再试")
						return
					}
					h.state.Catalog().Refresh(backend.RecentID)
					h.host.Invalidate()
				})
			}()
		})
	}
	if pl, ok := h.state.Playlist(pid); ok && playlistGroup(pl.Ref) == personalPlaylist && h.route.Page == PagePlaylist && h.route.ID == pid {
		m.Item("从歌单中移除").OnClick(func() {
			h.RequestRemoveTrack(pl, *tr)
		})
	}
}

func (h *Home) listMenu(m *ui.Menu, l *List) {
	if l == nil {
		return
	}
	if pl, ok := h.state.Playlist(l.ID); ok && playlistGroup(pl.Ref) == personalPlaylist && l.Spec.Kind == ListPlaylist {
		h.playlistMenu(m, pl)
		m.Separator()
	}
	if l.Spec.Kind == ListAlbum || l.Spec.Kind == ListArtist || l.Spec.Kind == ListGenre {
		m.Submenu("全部添加到歌单", func(sub *ui.Menu) {
			sub.Item("新建歌单…").OnClick(func() {
				h.RequestNewPlaylistFrom(l)
			})
			for _, pl := range h.state.personalPlaylists() {
				sub.Item(pl.Name).OnClick(func() {
					h.RequestAddList(pl, l)
				})
			}
		})
		m.Separator()
	}
	m.Item("刷新").OnClick(func() {
		l.Refresh()
		h.host.Invalidate()
	})
}

func (h *Home) RequestNewPlaylistFrom(l *List) {
	h.RequestNewPlaylist(nil)
	h.addList = l
}

func (h *Home) RequestAddList(pl pluginapi.Playlist, l *List) {
	if h == nil || h.state == nil || l == nil || l.Pages == nil {
		return
	}
	gen, ctx := h.state.Generation(), h.scope
	l.Pages.Whole(func(ok bool) {
		if ctx.Err() != nil || h.state.Generation() != gen {
			return
		}
		if !ok {
			h.host.Toast("加载歌曲失败，请稍后再试")
			return
		}
		tracks := make([]pluginapi.Track, 0, l.Pages.Len())
		for i := 0; i < l.Pages.Len(); i++ {
			if tr := l.Pages.Peek(i); tr != nil {
				tracks = append(tracks, *tr)
			}
		}
		h.RequestAddTracks(pl, tracks)
	})
}

package fnmusic

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
)

func FavoritesRoute() Route {
	return Route{Page: PagePlaylist, ID: backend.FavoritesID}
}

func ArtistSongsRoute(id int64, ref string) Route {
	return Route{Page: PagePlaylist, ID: id, Kind: backend.KindArtist, Query: ref}
}

func (h *Home) CloseTransient() {
	if h == nil {
		return
	}
	if h.accountOpen != nil {
		h.accountOpen.Set(false)
	}
	h.closePlaybackView()
	h.connectionGen++
	h.resetConnectionDialog()
	if h.nameOpen != nil {
		h.nameOpen.Set(false)
		h.deleteOpen.Set(false)
	}
}

func (h *Home) sidebar() {
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	h.searchField("搜索歌曲、歌手、播客", func(query string) {
		if query = strings.TrimSpace(query); query != "" {
			h.navigate(Route{Page: PageSearch, Query: query, Kind: "songs"})
		}
	})
	ui.ScrollView().Key("fnmusic-nav").TrackScroll(h.navScroll).Style(s.Grow(1), s.Margin(0, -6), s.Padding(0, 6), s.Gap(4)).Children(func() {
		ui.DynamicOn(func() [2]bool {
			c := h.connection.Get()
			return [2]bool{c.connecting, c.connected}
		}, func(mode [2]bool) {
			switch {
			case mode[0]:
				h.sidebarLoading()
			case !mode[1]:
				h.navItem(iconServer, "连接飞牛音乐", Route{Page: PageLibrary})
			default:
				h.navItem(iconNote, "音乐库", Route{Page: PageLibrary})
				ui.Show(func() bool { return h.connection.Get().folderEnabled }, func() {
					h.navItem(iconFolder, "文件夹", Route{Page: PageFolders})
				})
				h.navItem(iconGenre, "风格", Route{Page: PageGenres})
				h.navItem(iconAlbum, "专辑", Route{Page: PageAlbums})
				h.navItem(iconUser, "歌手", Route{Page: PageArtists})
				h.navItem(iconHeart, "我喜欢", FavoritesRoute())
				h.navItem(iconClock, "最近播放", Route{Page: PagePlaylist, ID: backend.RecentID})
				h.navItem(iconRadio, "漫游", Route{Page: PageRoam})
				ui.Show(func() bool {
					return slices.ContainsFunc(h.playlistView.Get(), func(pl pluginapi.Playlist) bool {
						return playlistGroup(pl.Ref) != personalPlaylist
					})
				}, func() { h.navItem(iconCharts, "在线发现", Route{Page: PageDiscover}) })
			}
		})
		ui.DynamicOn(func() Route {
			r := h.navigation.Get().route
			switch r.Page {
			case PageSearch, PageSearchAlbums, PageSearchArtists:
				return r
			default:
				return Route{}
			}
		}, func(r Route) {
			switch r.Page {
			case PageSearch, PageSearchAlbums, PageSearchArtists:
				h.navItem(iconSearch, "搜索结果", r)
			}
		})
		ui.Show(func() bool { return h.connection.Get().connected }, func() {
			playlistHeader(func() { h.RequestNewPlaylist(nil) })
			ui.For(func() []pluginapi.Playlist {
				var personal []pluginapi.Playlist
				for _, pl := range h.playlistView.Get() {
					if playlistGroup(pl.Ref) == personalPlaylist {
						personal = append(personal, pl)
					}
				}
				return personal
			}, func(pl pluginapi.Playlist) int64 { return pl.ID }, func(pl pluginapi.Playlist) {
				r := Route{Page: PagePlaylist, ID: pl.ID}
				h.playlistItem(fmt.Sprintf("fnmusic-playlist-%d", pl.ID), pl, func() bool { return h.navigation.Get().route == r },
					func(m *ui.Menu) { h.playlistMenu(m, pl) }, func() { h.navigate(r) })
			})
		})
	})
	ui.DynamicOn(h.connection.Get, func(c connectionView) {
		username, status := c.username, "未连接"
		switch {
		case c.connecting:
			if username == "" {
				username = "飞牛音乐"
			}
			status = "正在连接…"
		case c.connected:
			if username == "" {
				username = "飞牛音乐"
			}
			status = "飞牛音乐"
		case username == "":
			username = "飞牛音乐（未连接）"
		}
		if c.errorText != "" {
			status = "连接失败"
		}
		h.accountRow(username, status, h.accountActions())
	})
}

// sidebarLoading keeps the configured platform layout stable while the first
// connection and playlist request are in flight. Showing the connect CTA here
// made the sidebar flash to a different navigation tree on every launch.
func (h *Home) sidebarLoading() {
	// As many as the connected sidebar has, so it does not grow once in.
	for i, w := range []float32{56, 44, 36, 36, 36, 52, 64, 36} {
		ui.Row().Key(fmt.Sprintf("fnmusic-nav-loading-%d", i)).Style(s.Height(34), s.Padding(0, 10, 0, 10), s.Gap(10), s.Align(s.Center)).Children(func() {
			bone(5).Style(s.Width(17), s.Height(17))

			textBone(13.5, 1.3).Style(s.Width(w))
		})
	}
	// The playlists' heading, and a few of them.
	ui.Row().Key("fnmusic-nav-loading-lists").Style(s.Height(30), s.Padding(0, 10, 0, 10), s.Margin(14, 0, 0, 0), s.Align(s.Center)).Children(func() {
		textBone(12, 1.3).Style(s.Width(48))
	})
	for i, w := range []float32{88, 64, 104} {
		ui.Row().Key(fmt.Sprintf("fnmusic-nav-loading-list-%d", i)).Style(s.Height(40), s.Padding(0, 10, 0, 10), s.Gap(10), s.Align(s.Center)).Children(func() {
			bone(6).Style(s.Width(28), s.Height(28))

			textBone(13, 1.3).Style(s.Width(w))
		})
	}
}

package fnmusic

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) discoverPage() {
	c := ui.Current()
	innerWidth := func() float32 { return c.Size().Get().Width - sidebarWidth - 2*pagePad - 1 }
	type grid struct{ cards, features int }
	ui.DynamicOn(func() grid {
		features := 1
		if innerWidth() >= 550 {
			features = 2
		}
		return grid{max(2, int((innerWidth()+20)/(168+20))), features}
	}, func(cols grid) {
		ui.Dynamic(func() {
			groups := groupPlaylists(h.playlistView.Get())
			h.discoveryRows(groups, innerWidth, cols.cards, cols.features)
		})
	})
}

func (h *Home) discoveryRows(groups playlistGroups, innerWidth func() float32, cols, featureCols int) {
	catalog := h.state.Catalog()
	rows := []func(){func() {
		c := ui.Current()
		ui.Row().Style(s.Align(s.Start)).Children(func() {
			ui.Box().Style(s.Grow(1)).Children(func() { h.heading("在线发现", "") })

			iconButton(iconReload, 17, paletteFor(c.Theme()).muted, "刷新在线发现").
				Disabled(h.discoveryBusy.Get).OnClick(func() {
				h.refreshDiscovery(catalog)
			})
		})
	}}
	addSection := func(title string) {
		rows = append(rows, func() { h.section(title).Style(s.Margin(12, 0, 12, 0)) })
	}
	addCards := func(lists []pluginapi.Playlist, across int, gap float32, render func(pluginapi.Playlist)) {
		width := func() float32 { return max(0, (innerWidth()-gap*float32(across-1))/float32(across)) }
		for chunk := range slices.Chunk(lists, across) {
			rows = append(rows, func() {
				ui.Row().Style(s.Gap(gap), s.Margin(0, 0, 18, 0), s.Align(s.Stretch)).Children(func() {
					for _, pl := range chunk {
						ui.Box().Key(pl.ID).Style(s.Width(width), s.MinWidth(0)).Children(func() { render(pl) })
					}
				})
			})
		}
	}
	if lists := slices.Concat(groups[recommendedPlaylist], groups[accountPlaylist]); len(lists) > 0 {
		addSection("为你推荐")
		addCards(lists, cols, 20, h.discoveryCoverCard)
	}
	if lists := groups[chartPlaylist]; len(lists) > 0 {
		addSection("排行榜")
		featured := min(4, len(lists))
		addCards(lists[:featured], featureCols, 16, h.chartPreviewCard)
		addCards(lists[featured:], cols, 20, h.discoveryCoverCard)
	}
	if lists := groups[publicPlaylist]; len(lists) > 0 {
		addSection("精选歌单")
		addCards(lists, cols, 20, h.discoveryCoverCard)
	}

	if !groups.hasDiscovery() {
		rows = append(rows, func() {
			c := ui.Current()

			ui.Text("当前账号没有可用的推荐或榜单").Style(s.FontSize(14), s.TextColor(paletteFor(c.Theme()).muted))
		})
	}

	top, bottom := h.insets()
	ui.List(rowIndices(len(rows)), func(i int) int { return i }, func(i int, _ ui.ListRow) {
		ui.Column().Children(rows[i])
	}).Key("online-discovery").
		Style(s.Grow(1), s.Padding(top+pageGap, pagePad, bottom+48, pagePad)).ScrollbarInsets(s.Pad(top, 0, bottom, 0)).TrackScroll(h.cardScroll)
	h.followScrollEdges(h.cardScroll)
}

func (h *Home) refreshDiscovery(catalog *Catalog) {
	if h.discoveryBusy.Peek() {
		return
	}
	h.discoveryBusy.Set(true)
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		_, err := h.state.LoadPlaylists(ctx)
		h.postCurrent(gen, func() {
			h.discoveryBusy.Set(false)
			if err != nil {
				h.host.Toast("刷新在线发现失败")
			} else {
				h.publishPlaylists()
				for _, preview := range catalog.discoveryPreviews {
					preview.Reload()
				}
				for id, list := range catalog.Lists {
					if list.Spec.Kind == ListPlaylist && playlistGroup(list.Spec.Ref) != personalPlaylist {
						catalog.Refresh(id)
					}
				}
			}
			h.host.Invalidate()
		})
	}()
}

func (h *Home) openDiscoverPlaylist(id int64) {
	h.navigate(Route{Page: PagePlaylist, ID: id})
}

func (h *Home) playDiscoverPlaylist(id int64) {
	PlayList(h.host.Player(), h.state.Catalog().ListFor(id), 0)
}

func (h *Home) chartPreviewCard(pl pluginapi.Playlist) {
	c := ui.Current()
	preview := h.state.Catalog().discoveryPreview(pl.Ref)
	preview.At(0)

	p := paletteFor(c.Theme())
	title := playlistDisplayName(pl)
	card := ui.ButtonBase().Label(title).FocusRing(false).Style(s.MinHeight(112), s.Padding(12), s.Gap(14), s.Radius(14), s.Align(s.Center))

	card.Style(s.Background(p.hover), s.Hover(s.Background(p.press)))
	card.Children(func() {
		h.coverAtSize(pl.Cover(), 76, 9).Style(s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(5)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(700), s.SingleLine(true))

			ui.DynamicOn(preview.WatchPage(0), func(uint64) {
				for i := range discoveryPreviewSize {
					if tr := preview.Peek(i); tr != nil {
						ui.Row().Style(s.Gap(7)).Children(func() {

							ui.Textf("%d", i+1).Style(s.Width(10), s.FontSize(12), s.FontWeight(700), s.TextColor(p.muted))
							ui.RichText(func() {
								ui.Text(tr.Name).Style(s.FontWeight(500))
								ui.Text("  " + tr.ArtistNames()).Style(s.TextColor(p.muted))
							}).
								Style(s.FontSize(12), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
						})
					}
				}

				if preview.Peek(0) == nil && pl.TrackCount > 0 {

					ui.Textf("%d 首", pl.TrackCount).Style(s.FontSize(12), s.TextColor(p.muted))
				}
			})
		})
	})
	card.OnClick(func() {
		h.openDiscoverPlaylist(pl.ID)
	})
}

func (h *Home) discoveryCoverCard(pl pluginapi.Playlist) {
	sub := ""
	if pl.TrackCount > 0 {
		sub = fmt.Sprintf("%d 首", pl.TrackCount)
	}
	h.coverCard(playlistDisplayName(pl), pl.Cover(), 0, sub, func() { h.playDiscoverPlaylist(pl.ID) }).
		OnClick(func() { h.openDiscoverPlaylist(pl.ID) })
}

package fnmusic

import (
	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/sdk/pluginapi/paging"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

// cardsHeader is the compact header used by album and artist collections.
// Detail lists use listHeader, which has the three-line playlist layout.
func (h *Home) cardsHeader(title string, total int) {
	ui.Column().Style(s.Gap(4), s.Margin(0, 0, 18, 0)).Children(func() {
		ui.Text(title).Style(s.FontSize(30), s.FontWeight(700), s.LetterSpacing(-0.6))
		if total >= 0 {
			ui.Textf("共 %d 个", total).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		}
	})
}

func (h *Home) cardsHeaderWithSort(title string, total int, control sortControl) {
	ui.Row().Style(s.Margin(0, 0, 18, 0), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
			ui.Text(title).Style(s.FontSize(30), s.FontWeight(700), s.LetterSpacing(-0.6))
			if total >= 0 {
				ui.Textf("共 %d 个", total).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			}
		})
		control.button("fnmusic-cards-sort")
	})
}

func (h *Home) cardsHeaderSkeleton(sort bool) {
	ui.Row().Style(s.Margin(0, 0, 18, 0), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
			textBone(30, 1.2).Style(s.Width(s.Percent(32)))
			textBone(13, 1.3).Style(s.Width(52))
		})
		if sort {
			bone(15).Style(s.Height(30), s.Width(126))
		}
	})
}

func (h *Home) artistAlbumsHeader(meta pluginapi.Playlist, total int, control sortControl) {
	ui.Row().Style(s.Gap(28), s.Align(s.Start), s.Padding(0, 0, 26, 0)).Children(func() {
		h.coverAtSize(meta.Cover(), 212, 14)
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Text("歌手").Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.Accent))
			ui.Text(meta.Name).Style(s.FontSize(30), s.FontWeight(800), s.LetterSpacing(-0.6), s.MaxLines(2), s.LineHeight(1.2))
			ui.Textf("%d 张专辑", total).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				h.artistTabs(meta.ID, meta.Ref, 1)
				ui.Box().Style(s.Grow(1))
				control.button("fnmusic-artist-album-sort")
			})
		})
	})
}

func (h *Home) artistAlbumsHeaderSkeleton() {
	ui.Row().Style(s.Gap(28), s.Align(s.Start), s.Padding(0, 0, 26, 0)).Children(func() {
		bone(14).Style(s.Width(212), s.Height(212))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			textBone(12, 1.3).Style(s.Width(36))
			textBone(30, 1.2).Style(s.Width(s.Percent(42)))
			textBone(13, 1.3).Style(s.Width(90))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				bone(12).Style(s.Height(24), s.Width(116))
				ui.Box().Style(s.Grow(1))
				bone(15).Style(s.Height(30), s.Width(140))
			})
		})
	})
}

func (h *Home) openCard(id int64) {
	if h == nil || h.state == nil || h.host == nil {
		return
	}
	h.navigate(h.cardRoute(id))
}

func (h *Home) cardRoute(id int64) Route {
	r := Route{Page: PagePlaylist, ID: id}
	c := h.state.Catalog()
	if c == nil {
		return r
	}
	if meta := c.Meta[id]; meta.ID != 0 {
		r.Kind, r.Query = meta.Kind, meta.Ref
	} else {
		// Search result cards may be opened before the pager's landed callback
		// updates Meta; inspect the already loaded card pages directly.
		for _, p := range []*paging.Pager[pluginapi.Playlist]{c.SearchAlbums, c.SearchArtists, c.Albums, c.Artists} {
			if p == nil {
				continue
			}
			if i := p.IndexOf(func(pl *pluginapi.Playlist) bool { return pl != nil && pl.ID == id }); i >= 0 {
				if pl := p.Peek(i); pl != nil {
					r.Kind, r.Query = pl.Kind, pl.Ref
					break
				}
			}
		}
	}
	return r
}

// cardRouteFrom keeps the provider identity that was rendered with a card.
// Resolving a card by ID alone is unsafe while a page is still landing: the
// catalog metadata may not have been published yet, and an album/artist can
// otherwise fall back to the playlist endpoint.
func (h *Home) cardRouteFrom(p *paging.Pager[pluginapi.Playlist], id int64) Route {
	if p != nil {
		if i := p.IndexOf(func(pl *pluginapi.Playlist) bool { return pl != nil && pl.ID == id }); i >= 0 {
			if pl := p.Peek(i); pl != nil {
				return Route{Page: PagePlaylist, ID: pl.ID, Kind: pl.Kind, Query: pl.Ref}
			}
		}
	}
	return h.cardRoute(id)
}

func (h *Home) openCardFrom(p *paging.Pager[pluginapi.Playlist], id int64) {
	h.navigate(h.cardRouteFrom(p, id))
}

func (h *Home) playCardFrom(p *paging.Pager[pluginapi.Playlist], id int64) {
	if h == nil || h.state == nil || h.host == nil {
		return
	}
	c := h.state.Catalog()
	if c == nil {
		return
	}
	r := h.cardRouteFrom(p, id)
	l := c.ListForRoute(id, r.Kind, r.Query)
	if l == nil || l.Pages == nil {
		return
	}
	gen := h.state.Generation()
	l.Pages.When(0, func(ok bool) {
		if ok && h.state.Generation() == gen {
			PlayList(h.host.Player(), l, 0)
		}
	})
}

func (h *Home) playCard(id int64) { h.playCardFrom(nil, id) }

func (h *Home) cardSkeletonView() CardView {
	view := CardView{}
	switch h.route.Page {
	case PageAlbums, PageArtists, PageGenres:
		view.HeaderSkeleton = func() { h.cardsHeaderSkeleton(true) }
		if h.route.Page == PageGenres {
			view.Meta = true
		}
	case PageArtistAlbums:
		view.HeaderSkeleton = h.artistAlbumsHeaderSkeleton
	case PageSearchAlbums, PageSearchArtists:
		view.HeaderSkeleton = func() { h.cardsHeaderSkeleton(false) }
	}
	return view
}

func (h *Home) cardsPage() {
	catalog := h.state.Catalog()
	switch h.route.Page {
	case PageSearch, PageSearchAlbums, PageSearchArtists:
		if catalog.SearchList == nil || catalog.SearchList.Spec.Query != h.route.Query {
			if err := catalog.Search(h.route.Query); err != nil {
				h.centered("搜索暂不可用", nil)
				return
			}
		}
	}
	switch h.route.Page {
	case PageSearch:
		list := catalog.SearchList
		h.renderSearch(SearchResults{Query: h.route.Query, Songs: list.Pages, Albums: catalog.SearchAlbums, Artists: catalog.SearchArtists}, SearchView{Play: func(i int) {
			PlayList(h.host.Player(), list, i)
		}, PlayCard: func(id int64) { h.playCardFrom(nil, id) }, TrackMenu: h.trackMenu, Liked: h.state.Liked, Favorite: h.RequestFavorite, OpenList: h.openCard, OpenCards: func(kind string) {
			page := PageSearchArtists
			if kind == "albums" {
				page = PageSearchAlbums
			}
			h.navigate(Route{Page: page, Query: h.route.Query})
		}})
	case PageSearchAlbums:
		cards := catalog.SearchAlbums
		if cards == nil {
			h.renderCards(nil, CardView{Title: "专辑 · “" + h.route.Query + "”"})
			break
		}
		h.renderCards(cards, CardView{
			Title: "专辑 · “" + h.route.Query + "”", Count: cards.Total(),
			Header:         func() { h.cardsHeader("专辑 · “"+h.route.Query+"”", cards.Total()) },
			HeaderSkeleton: func() { h.cardsHeaderSkeleton(false) },
			OnOpen:         func(id int64) { h.openCardFrom(cards, id) },
			OnPlay:         func(id int64) { h.playCardFrom(cards, id) },
			Placeholder:    iconNote,
		})
	case PageSearchArtists:
		cards := catalog.SearchArtists
		if cards == nil {
			h.renderCards(nil, CardView{Title: "歌手 · “" + h.route.Query + "”"})
			break
		}
		h.renderCards(cards, CardView{
			Title: "歌手 · “" + h.route.Query + "”", Count: cards.Total(),
			Header:         func() { h.cardsHeader("歌手 · “"+h.route.Query+"”", cards.Total()) },
			HeaderSkeleton: func() { h.cardsHeaderSkeleton(false) },
			OnOpen:         func(id int64) { h.openCardFrom(cards, id) },
			OnPlay:         func(id int64) { h.playCardFrom(cards, id) },
			Placeholder:    iconUser,
		})
	case PageAlbums:
		cards := h.state.Catalog().AlbumsList()
		if cards == nil {
			h.renderCards(nil, CardView{Title: "专辑"})
			break
		}
		control := h.albumSort()
		h.renderCards(cards, CardView{
			Title: "专辑", Count: cards.Total(),
			Header:         func() { h.cardsHeaderWithSort("专辑", cards.Total(), control) },
			HeaderSkeleton: func() { h.cardsHeaderSkeleton(true) },
			OnOpen:         func(id int64) { h.openCardFrom(cards, id) },
			OnPlay:         func(id int64) { h.playCardFrom(cards, id) },
			Placeholder:    iconNote,
		})
	case PageArtists:
		cards := h.state.Catalog().ArtistsList()
		if cards == nil {
			h.renderCards(nil, CardView{Title: "歌手"})
			break
		}
		control := h.artistSort()
		h.renderCards(cards, CardView{
			Title: "歌手", Count: cards.Total(),
			Header:         func() { h.cardsHeaderWithSort("歌手", cards.Total(), control) },
			HeaderSkeleton: func() { h.cardsHeaderSkeleton(true) },
			OnOpen:         func(id int64) { h.openCardFrom(cards, id) },
			OnPlay:         func(id int64) { h.playCardFrom(cards, id) },
			Placeholder:    iconUser,
		})
	case PageArtistAlbums:
		h.artistAlbumsPage()
	}
}

func (h *Home) artistAlbumsPage() {
	catalog := h.state.Catalog()
	meta, ok := catalog.Meta[h.route.ID]
	if !ok {
		meta = pluginapi.Playlist{ID: h.route.ID, Name: "歌手", Ref: h.route.Query, Kind: backend.KindArtist}
	}
	if meta.ID == 0 {
		meta.ID = h.route.ID
	}
	if meta.Ref == "" {
		meta.Ref = h.route.Query
	}
	cards := catalog.ArtistAlbumsList(h.route.ID, meta.Ref)
	if cards == nil {
		h.renderCards(nil, CardView{Title: meta.Name})
		return
	}
	control := h.artistAlbumSort(h.route.ID)
	h.renderCards(cards, CardView{
		Title: meta.Name, Count: cards.Total(),
		Header:         func() { h.artistAlbumsHeader(meta, cards.Total(), control) },
		HeaderSkeleton: h.artistAlbumsHeaderSkeleton,
		OnOpen:         func(id int64) { h.openCardFrom(cards, id) },
		OnPlay:         func(id int64) { h.playCardFrom(cards, id) },
		Placeholder:    iconNote,
	})
}

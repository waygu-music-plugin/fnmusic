package fnmusic

import (
	"fmt"
	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (h *Home) listHeader(l *List) {
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 0, 26, 0)).Children(func() {
		if l.Spec.Kind == ListGenre && l.CoverURL == "" {
			// A style has no cover; its own art stands for it, not its
			// first song's.
			genreArt(l.Name, 212, 14).Style(s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: s.RGBA(0, 0, 0, 0.24)}))
		} else {
			h.coverAtSize(l.Cover(), 212, 14).Style(s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: s.RGBA(0, 0, 0, 0.24)}))
		}
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {

			if l.HeaderKind != "" && l.HeaderKind != l.Name {
				ui.Text(l.HeaderKind).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.Accent))
			}
			ui.Text(l.Name).Style(s.FontSize(30), s.FontWeight(800), s.LetterSpacing(-0.6), s.MaxLines(2), s.LineHeight(1.2))
			meta := []string{"飞牛音乐"}
			if l.Sub != "" {
				meta = append(meta, l.Sub)
			}
			if l.Pages.Total() >= 0 {
				meta = append(meta, fmt.Sprintf("%d 首", l.Pages.Total()))
			}
			if len(meta) > 0 {
				ui.Text(strings.Join(meta, " · ")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			}
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				actionPill("fnmusic-list-play", iconPlay, "播放", true).OnClick(func() {
					PlayList(h.host.Player(), l, 0)
				})
				shuffleLabel := "随机播放"
				if l.shuffling() {
					shuffleLabel = "正在准备…"
				}
				actionPill("fnmusic-list-shuffle", iconShuffle, shuffleLabel, false).OnClick(func() {
					ShuffleList(h.scope, h.host.Player(), l, h.host.Post)
				})
				h.moreButton("fnmusic-list-more", func(m *ui.Menu) { h.listMenu(m, l) })
				ui.Box().Style(s.Grow(1))
				if control, ok := h.listSort(l); ok {
					control.button("fnmusic-list-sort")
				}
			})
		})
	})
}

// artistListHeader keeps the artist-view switch in the same row on both the
// song and album pages. The song actions sit below it.
func (h *Home) artistListHeader(l *List) {
	ui.Row().Style(s.Gap(28), s.Align(s.Start), s.Padding(0, 12, 26, 12)).Children(func() {
		h.coverAtSize(l.Cover(), 212, 14).Style(s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: s.RGBA(0, 0, 0, 0.24)}))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {

			if l.HeaderKind != "" && l.HeaderKind != l.Name {
				ui.Text(l.HeaderKind).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.Accent))
			}
			ui.Text(l.Name).Style(s.FontSize(30), s.FontWeight(800), s.LetterSpacing(-0.6), s.MaxLines(2), s.LineHeight(1.2))
			meta := []string{"飞牛音乐"}
			if l.Sub != "" {
				meta = append(meta, l.Sub)
			}
			if l.Pages.Total() >= 0 {
				meta = append(meta, fmt.Sprintf("%d 首", l.Pages.Total()))
			}
			ui.Text(strings.Join(meta, " · ")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				h.artistTabs(l.ID, l.Spec.Ref, 0)
				ui.Box().Style(s.Grow(1))
				if control, ok := h.listSort(l); ok {
					control.button("fnmusic-artist-track-sort")
				}
			})
			ui.Row().Style(s.Gap(10), s.Margin(2, 0, 0, 0), s.Align(s.Center)).Children(func() {
				actionPill("fnmusic-list-play", iconPlay, "播放", true).OnClick(func() {
					PlayList(h.host.Player(), l, 0)
				})
				shuffleLabel := "随机播放"
				if l.shuffling() {
					shuffleLabel = "正在准备…"
				}
				actionPill("fnmusic-list-shuffle", iconShuffle, shuffleLabel, false).OnClick(func() {
					ShuffleList(h.scope, h.host.Player(), l, h.host.Post)
				})
				h.moreButton("fnmusic-list-more", func(m *ui.Menu) { h.listMenu(m, l) })
			})
		})
	})
}

func (h *Home) artistListHeaderSkeleton(l *List) {
	ui.Row().Style(s.Gap(28), s.Align(s.Start), s.Padding(0, 12, 26, 12)).Children(func() {
		bone(14).Style(s.Width(212), s.Height(212))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			textBone(12, 1.3).Style(s.Width(36))
			textBone(30, 1.2).Style(s.Width(s.Percent(48)))
			textBone(13, 1.3).Style(s.Width(180))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				bone(12).Style(s.Height(24), s.Width(116))
				ui.Box().Style(s.Grow(1))
				if _, ok := h.listSort(l); ok {
					bone(15).Style(s.Height(30), s.Width(140))
				}
			})
			ui.Row().Style(s.Gap(10), s.Margin(2, 0, 0, 0), s.Align(s.Center)).Children(func() {
				bone(18).Style(s.Width(92), s.Height(36))
				bone(18).Style(s.Width(120), s.Height(36))
				bone(17).Style(s.Width(34), s.Height(34))
			})
		})
	})
}

func (h *Home) listPage() {
	l := h.state.Catalog().ListForRoute(h.route.ID, h.route.Kind, h.route.Query)
	if h.route.Page == PageLibrary {
		l = h.state.Catalog().ListFor(backend.LibraryID)
	}
	if l != nil && l.Pages != nil {
		h.renderTracks(l.Pages, TrackView{
			Title: l.Name, Sub: l.Kind, Cover: listHeroCover(l),
			OnPlay: func(i int) { PlayList(h.host.Player(), l, i) },
			Header: func() {
				if l.Spec.Kind == ListArtist {
					h.artistListHeader(l)
				} else {
					h.listHeader(l)
				}
			},
			HeaderSkeleton: func() {
				if l.Spec.Kind == ListArtist {
					h.artistListHeaderSkeleton(l)
				} else {
					h.listHeaderSkeleton(l)
				}
			},
			Menu:     h.trackMenu,
			Liked:    h.state.Liked,
			Favorite: h.RequestFavorite,
			// Keep the same wide-row album metadata as the archived Feiniu
			// list; the shared renderer only hides it on narrow windows.
			ShowAlbum: l.Spec.Kind != ListAlbum && l.Spec.Kind != ListArtist,
		})
	} else {
		fallback := h.routeListSkeleton()
		h.platformTrackSkeleton(TrackView{
			ShowAlbum: fallback.Spec.Kind != ListAlbum && fallback.Spec.Kind != ListArtist,
			HeaderSkeleton: func() {
				if fallback.Spec.Kind == ListArtist {
					h.artistListHeaderSkeleton(fallback)
				} else {
					h.listHeaderSkeleton(fallback)
				}
			},
		})
	}
}

func (h *Home) routeListSkeleton() *List {
	kind := ListPlaylist
	switch h.route.Page {
	case PageLibrary:
		kind = ListLibrary
	case PagePlaylist:
		switch {
		case h.route.ID == backend.FavoritesID:
			kind = ListFavorites
		case h.route.ID == backend.RecentID:
			kind = ListRecent
		case h.route.Kind == backend.KindAlbum:
			kind = ListAlbum
		case h.route.Kind == backend.KindArtist:
			kind = ListArtist
		case h.route.Kind == backend.KindGenre:
			kind = ListGenre
		}
	}
	return &List{Spec: Spec{Kind: kind, Ref: h.route.Query}}
}

// listHeaderSkeleton reserves the whole list header without exposing the
// labels or actions already known to the page.
func (h *Home) listHeaderSkeleton(l *List) {
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 0, 26, 0)).Children(func() {
		bone(14).Style(s.Width(212), s.Height(212))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			if l == nil || l.HeaderKind != "" && l.HeaderKind != l.Name {
				textBone(12, 1.3).Style(s.Width(36))
			}
			textBone(30, 1.2).Style(s.Width(s.Percent(48)))
			textBone(13, 1.3).Style(s.Width(180))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				bone(18).Style(s.Width(92), s.Height(36))
				bone(18).Style(s.Width(120), s.Height(36))
				bone(17).Style(s.Width(34), s.Height(34))
				ui.Box().Style(s.Grow(1))
				if _, ok := h.listSort(l); ok {
					bone(15).Style(s.Height(30), s.Width(126))
				}
			})
		})
	})
}

// listHeroCover is the cover the list's header shows, which the page waits
// a moment for; a style's drawn art needs no waiting.
func listHeroCover(l *List) string {
	if l.Spec.Kind == ListGenre && l.CoverURL == "" {
		return ""
	}
	return l.Cover()
}

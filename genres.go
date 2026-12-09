package fnmusic

// Feiniu style pages. The styles are cards, as the albums are, and a style
// opens as a song list like an album's; both go through the shared card and
// list renderers, so only the sorts and the menu are the style's own.

import (
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) genrePage() {
	catalog := h.state.Catalog()
	cards := catalog.GenresList()
	if cards == nil {
		h.listPage()
		return
	}
	control := h.genreSort()
	h.renderCards(cards, CardView{
		Title: "风格", Count: cards.Total(),
		Header:         func() { h.cardsHeaderWithSort("风格", cards.Total(), control) },
		HeaderSkeleton: func() { h.cardsHeaderSkeleton(true) },
		Meta:           true,
		OnOpen:         func(id int64) { h.openCardFrom(cards, id) },
		OnPlay:         func(id int64) { h.playCardFrom(cards, id) },
		Art: func(p *ui.Painter, r ui.Rect, card *pluginapi.Playlist, radius float32) {
			drawGenreArt(p, r, card.Name, radius)
		},
	})
}

package fnmusic

import (
	backend "github.com/waygu-music-plugin/fnmusic/internal/client"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/desktop"
)

type sortField struct {
	field string
	label string
}

type sortControl struct {
	policy  backend.SortPolicy
	fields  []sortField
	current string
	onSort  func(string)
}

func (s sortControl) normalized() (sortField, string) {
	value := s.policy.Normalize(s.current)
	field, order, _ := backend.SplitSort(value)
	for _, option := range s.fields {
		if option.field == field {
			return option, order
		}
	}
	defField, defOrder, _ := backend.SplitSort(s.policy.Default)
	return sortField{field: defField, label: defField}, defOrder
}

func (s sortControl) button(key string) ui.Element {
	current := ui.NewSignal(s.current)
	choice := func() (sortField, string) {
		control := s
		control.current = current.Get()
		return control.normalized()
	}
	change := func(value string) {
		current.Set(value)
		s.onSort(value)
	}
	b := ui.ButtonBase().Key(key).Style(style.Height(30), style.Padding(0, 12, 0, 12), style.Radius(999), style.Gap(6), style.Align(style.Center)).FocusRing(false).Label("排序")
	b.Style(style.Hover(style.Background(style.Palette.Text.Alpha(.06))))
	b.Children(func() {
		ui.Text(func() string {
			field, order := choice()
			arrow := "↑"
			if order == backend.SortOrderDesc {
				arrow = "↓"
			}
			return "排序 · " + field.label + " " + arrow
		}).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
	})
	b.Menu(func(m *ui.Menu) {
		field, order := choice()
		for _, option := range s.fields {
			m.Item(option.label).Checked(option.field == field.field).OnClick(func() {
				if option.field != field.field {
					_, defaultOrder, _ := backend.SplitSort(s.policy.Default)
					change(backend.SortValue(option.field, defaultOrder))
				}
			})
		}
		m.Separator()
		for _, option := range []struct {
			order string
			label string
		}{
			{backend.SortOrderAsc, "升序 ↑"},
			{backend.SortOrderDesc, "降序 ↓"},
		} {
			m.Item(option.label).Checked(order == option.order).OnClick(func() {
				if order != option.order {
					change(backend.SortValue(field.field, option.order))
				}
			})
		}
	})
	return b
}

var (
	librarySortFields = []sortField{
		{backend.SortFieldCreatedAt, "添加日期"},
		{backend.SortFieldTitle, "歌曲名"},
	}
	favoriteSortFields = []sortField{
		{backend.SortFieldFavoriteAt, "收藏日期"},
		{backend.SortFieldTitle, "歌曲名"},
	}
	albumSortFields = []sortField{
		{backend.SortFieldAlbumAddedAt, "更新日期"},
		{backend.SortFieldReleaseYear, "发行年份"},
		{backend.SortFieldName, "专辑名"},
		{backend.SortFieldArtistName, "歌手名"},
		{backend.SortFieldTrackCount, "歌曲数"},
	}
	albumTrackSortFields = []sortField{
		{backend.SortFieldTrackNo, "序号"},
		{backend.SortFieldTitle, "标题"},
	}
	artistSortFields = []sortField{
		{backend.SortFieldName, "歌手名"},
		{backend.SortFieldTrackCount, "歌曲数"},
		{backend.SortFieldAlbumCount, "专辑数"},
	}
	artistTrackSortFields = []sortField{
		{backend.SortFieldCreatedAt, "添加日期"},
	}
	artistAlbumSortFields = []sortField{
		{backend.SortFieldAlbumAddedAt, "更新日期"},
		{backend.SortFieldReleaseYear, "发行年份"},
		{backend.SortFieldName, "标题"},
		{backend.SortFieldTrackCount, "歌曲数"},
	}
	genreSortFields = []sortField{
		{backend.SortFieldName, "风格名"},
		{backend.SortFieldTrackCount, "歌曲数"},
	}
	genreTrackSortFields = []sortField{
		{backend.SortFieldCreatedAt, "添加日期"},
		{backend.SortFieldArtistName, "歌手"},
	}
)

func newSortControl(policy backend.SortPolicy, fields []sortField, current string, onSort func(string)) sortControl {
	return sortControl{policy: policy, fields: fields, current: current, onSort: onSort}
}

func (h *Home) listSort(l *List) (sortControl, bool) {
	if l == nil {
		return sortControl{}, false
	}
	switch l.Spec.Kind {
	case ListLibrary:
		return h.librarySort(), true
	case ListFavorites:
		return h.favoriteSort(), true
	case ListAlbum:
		return h.albumTrackSort(), true
	case ListArtist:
		return h.artistTrackSort(), true
	case ListGenre:
		return h.genreTrackSort(), true
	default:
		return sortControl{}, false
	}
}

func (h *Home) artistTabs(id int64, ref string, active int) {
	at := ui.NewSignal(active)
	desktop.Segmented(at, "歌曲", "专辑").OnChange(func() {
		route := ArtistSongsRoute(id, ref)
		if at.Get() == 1 {
			route.Page = PageArtistAlbums
		}
		h.navigate(route)
	})
}

func (h *Home) librarySort() sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.LibrarySortPolicy, librarySortFields, c.LibrarySort, func(v string) {
		c.LibrarySort = v
		h.rememberSort(sortKeyLibrary, v)
		h.applyListSort(c)
	})
}

func (h *Home) favoriteSort() sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.FavoriteSortPolicy, favoriteSortFields, c.FavoriteSort, func(v string) {
		c.FavoriteSort = v
		h.rememberSort(sortKeyFavorites, v)
		h.applyListSort(c)
	})
}

func (h *Home) albumSort() sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.AlbumListSortPolicy, albumSortFields, c.AlbumSort, func(v string) {
		c.AlbumSort = v
		if c.Albums != nil {
			c.Albums.Reload()
		}
		h.rememberSort(sortKeyAlbums, v)
		h.host.Invalidate()
	})
}

func (h *Home) albumTrackSort() sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.AlbumTrackSortPolicy, albumTrackSortFields, c.AlbumDetailSort, func(v string) {
		c.AlbumDetailSort = v
		h.rememberSort(sortKeyAlbumDetail, v)
		h.applyListSort(c)
	})
}

func (h *Home) artistSort() sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.ArtistListSortPolicy, artistSortFields, c.ArtistSort, func(v string) {
		c.ArtistSort = v
		if c.Artists != nil {
			c.Artists.Reload()
		}
		h.rememberSort(sortKeyArtists, v)
		h.host.Invalidate()
	})
}

func (h *Home) artistTrackSort() sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.ArtistTrackSortPolicy, artistTrackSortFields, c.ArtistTrackSort, func(v string) {
		c.ArtistTrackSort = v
		h.rememberSort(sortKeyArtistTracks, v)
		h.applyListSort(c)
	})
}

func (h *Home) artistAlbumSort(id int64) sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.ArtistAlbumSortPolicy, artistAlbumSortFields, c.ArtistAlbumSort, func(v string) {
		c.ArtistAlbumSort = v
		if p := c.ArtistAlbums[id]; p != nil {
			p.Reload()
		}
		h.rememberSort(sortKeyArtistAlbums, v)
		h.host.Invalidate()
	})
}

func (h *Home) genreSort() sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.GenreListSortPolicy, genreSortFields, c.GenreSort, func(v string) {
		c.GenreSort = v
		if c.Genres != nil {
			c.Genres.Reload()
		}
		h.rememberSort(sortKeyGenres, v)
		h.host.Invalidate()
	})
}

func (h *Home) genreTrackSort() sortControl {
	c := h.state.Catalog()
	return newSortControl(backend.GenreTrackSortPolicy, genreTrackSortFields, c.GenreTrackSort, func(v string) {
		c.GenreTrackSort = v
		h.rememberSort(sortKeyGenreTracks, v)
		h.applyListSort(c)
	})
}

func (h *Home) applyListSort(c *Catalog) {
	if h.route.Page == PageLibrary {
		c.ListFor(backend.LibraryID)
		return
	}
	c.ListForRoute(h.route.ID, h.route.Kind, h.route.Query)
}

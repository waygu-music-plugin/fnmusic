package fnmusic

import (
	"context"
	"reflect"
	"time"

	"github.com/egoist/mygo/ui"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

// Home owns the Feiniu navigation and page selection. It deliberately does
// not know the root app's route type or render implementation.
type Home struct {
	favoriteView       *ui.Signal[uint64]
	state              *State
	scope              context.Context
	host               Host
	runtime            *RuntimeAdapter
	route              Route
	history            []Route
	forward            []Route
	navigation         *ui.Signal[navigationView]
	connection         *ui.Signal[connectionView]
	playlistView       *ui.Signal[[]pluginapi.Playlist]
	discoveryBusy      *ui.Signal[bool]
	nowPlayingViewOpen *ui.Signal[bool]

	laidOutRoute            Route
	trackScroll, cardScroll *ui.ScrollState
	platformHeroSince       time.Time
	underTop, underBottom   bool
	edgeRevision            *ui.Signal[uint64]
	rowBars                 barState
	playbackView

	searchInput ui.Element

	// Keep the connection draft with the platform until the settings window opens.
	formAddress, formUser, formPassword string
	formCode                            string
	formMode                            string
	formHTTPS                           bool
	connectionOpen                      *ui.Signal[bool]
	connectionBusy                      *ui.Signal[bool]
	connectionError                     *ui.Signal[string]
	connectionGen                       uint64
	accountOpen                         *ui.Signal[bool]
	search                              string
	sortGen                             uint64
	navScroll                           *ui.ScrollState
	nameOpen                            *ui.Signal[bool]
	deleteOpen                          *ui.Signal[bool]
	name                                string
	rename                              *pluginapi.Playlist
	delete                              *pluginapi.Playlist
	addTracks                           []pluginapi.Track
	addList                             *List
	folders                             *folderViewState
	locateGen                           uint64
}

type navigationView struct {
	route         Route
	back, forward bool
}

type connectionView struct {
	connecting, connected bool
	username, errorText   string
	folderEnabled         bool
}

func (h *Home) publishNavigation() {
	h.navigation.Set(navigationView{h.route, h.CanBack(), h.CanForward()})
}

func (h *Home) publishConnection() {
	if h.state != nil {
		view := connectionView{
			connecting: h.state.Connecting(), connected: h.state.Connected(),
			username: h.state.Config().Username, folderEnabled: h.state.FolderViewEnabled(),
		}
		if err := h.state.Error(); err != nil {
			view.errorText = err.Error()
		}
		h.connection.Set(view)
		if h.discoveryBusy != nil && !view.connected {
			h.discoveryBusy.Set(false)
		}
		h.publishPlaylists()
	}
}

func (h *Home) publishPlaylists() {
	if h.playlistView != nil && h.state != nil {
		h.playlistView.Set(h.state.Playlists())
	}
}

func (h *Home) setNowPlaying(open bool) {
	h.nowPlaying = open
	h.nowPlayingViewOpen.Set(open)
}

func (h *Home) postCurrent(gen uint64, fn func()) {
	if h == nil || h.host == nil {
		return
	}
	h.host.Post(func() {
		if h.state == nil || h.state.Generation() != gen {
			return
		}
		fn()
	})
}

func (h *Home) postResult(ctx context.Context, fn func()) {
	if h.host == nil || ctx.Err() != nil {
		return
	}
	h.host.Post(func() {
		if ctx.Err() == nil {
			fn()
		}
	})
}

func NewHome(state *State, host Host, runtimes ...*RuntimeAdapter) *Home {
	var runtime *RuntimeAdapter
	if len(runtimes) > 0 {
		runtime = runtimes[0]
	}
	if runtime == nil {
		runtime = NewRuntime(state, nil)
	}
	h := &Home{scope: context.Background(), state: state, host: host, runtime: runtime, route: Route{Page: PageLibrary}, navScroll: ui.NewScrollState()}
	h.navigation = ui.NewSignal(navigationView{route: h.route})
	h.connection = ui.NewSignal(connectionView{})
	h.discoveryBusy = ui.NewSignal(false)
	h.playlistView = ui.NewSignalFunc([]pluginapi.Playlist(nil), func(a, b []pluginapi.Playlist) bool { return reflect.DeepEqual(a, b) })
	h.accountOpen = ui.NewSignal(false)
	h.nameOpen, h.deleteOpen = ui.NewSignal(false), ui.NewSignal(false)
	h.connectionOpen = ui.NewSignal(false)
	h.connectionBusy = ui.NewSignal(false)
	h.connectionError = ui.NewSignal("")
	h.nowPlayingViewOpen = ui.NewSignal(false)
	h.publishConnection()
	h.resetPageLayout()
	h.folders = newFolderViewState(h)
	if state != nil {
		cfg := toConnectionConfig(state.Config())
		h.formAddress, h.formUser, h.formCode = cfg.Address, cfg.Username, cfg.AccessCode
		h.formMode, h.formHTTPS = cfg.Mode, cfg.HTTPS
	}
	h.restoreSorts()
	return h
}

func (h *Home) State() *State { return h.state }

func (h *Home) Route() Route { return h.route }

func (h *Home) CanBack() bool    { return h != nil && len(h.history) > 0 }
func (h *Home) CanForward() bool { return h != nil && len(h.forward) > 0 }

// ResetNavigation selects a platform page without carrying navigation from a
// previous connection or platform session.
func (h *Home) ResetNavigation(route Route) {
	if h == nil {
		return
	}
	if route.Page == "" {
		route.Page = PageLibrary
	}
	h.history, h.forward = nil, nil
	h.resetPageLayout()
	h.openRoute(route)
	h.publishConnection()
}

func (h *Home) SearchText() *string {
	if h == nil {
		return nil
	}
	return &h.search
}

func (h *Home) Open(route Route) {
	if h == nil {
		return
	}
	if route.Page == "" {
		route.Page = PageLibrary
	}
	if route == h.route {
		return
	}
	h.history = append(h.history, h.route)
	h.forward = nil
	h.openRoute(route)
}

func (h *Home) openRoute(route Route) {
	h.route = route
	if h.laidOutRoute != route {
		h.resetPageLayout()
	}
	h.publishNavigation()
}

func (h *Home) trimListArtwork() {
	if h == nil || h.host == nil {
		return
	}
	if trimmer, ok := h.host.(pluginapi.ArtworkTrimmer); ok {
		trimmer.TrimArtwork()
	}
}

func (h *Home) Back() {
	if h == nil || len(h.history) == 0 {
		return
	}
	n := len(h.history) - 1
	route := h.history[n]
	h.history = h.history[:n]
	h.forward = append(h.forward, h.route)
	h.openRoute(route)
}

func (h *Home) Forward() {
	if h == nil || len(h.forward) == 0 {
		return
	}
	n := len(h.forward) - 1
	route := h.forward[n]
	h.forward = h.forward[:n]
	h.history = append(h.history, h.route)
	h.openRoute(route)
}

func (h *Home) navigate(route Route) {
	h.Open(route)
	h.setNowPlaying(false)
	h.host.Invalidate()
}

func (h *Home) Content() {
	if h == nil || h.host == nil || h.state == nil {
		return
	}
	type pageScene struct {
		route Route
		connectionView
	}
	ui.DynamicOn(func() pageScene {
		return pageScene{h.navigation.Get().route, h.connection.Get()}
	}, func(scene pageScene) { h.renderPage(scene.route, scene.connectionView) })
	h.dialogs()
}

func (h *Home) renderPage(route Route, connection connectionView) {
	if connection.connecting {
		h.connectionLoading()
		return
	}
	h.syncSorts()
	if !connection.connected {
		h.connectionPage()
		return
	}
	switch route.Page {
	case PageSearch, PageSearchAlbums, PageSearchArtists, PageAlbums, PageArtists, PageArtistAlbums:
		h.cardsPage()
	case PageRoam:
		h.roamPage()
	case PageFolders:
		h.folderPage()
	case PageGenres:
		h.genrePage()
	case PageDiscover:
		h.discoverPage()
	default:
		h.listPage()
	}
}

// connectionLoading keeps the selected page's layout while the session connects.
func (h *Home) connectionLoading() {
	switch h.route.Page {
	case PageSearch:
		h.platformSearchSkeleton()
	case PageSearchAlbums, PageSearchArtists, PageAlbums, PageArtists, PageArtistAlbums, PageGenres:
		h.platformCardsSkeleton(h.cardSkeletonView())
	case PageFolders:
		if h.route.Query == "" {
			h.folderRootsSkeleton()
		} else {
			h.folderContentSkeleton()
		}
	case PageRoam:
		h.roamSkeleton()
	case PageDiscover:
		h.platformCardsSkeleton(CardView{})
	default:
		var l *List
		id := h.route.ID
		if h.route.Page == PageLibrary {
			id = backend.LibraryID
		}
		if catalog := h.state.Catalog(); catalog != nil {
			l = catalog.Lists[id]
		}
		if l == nil {
			l = h.routeListSkeleton()
		}
		h.platformTrackSkeleton(TrackView{
			ShowAlbum: l.Spec.Kind != ListAlbum && l.Spec.Kind != ListArtist,
			HeaderSkeleton: func() {
				if l.Spec.Kind == ListArtist {
					h.artistListHeaderSkeleton(l)
				} else {
					h.listHeaderSkeleton(l)
				}
			},
		})
	}
}

func (h *Home) ReportStarted(tr *pluginapi.Track) {
	if h == nil || h.state == nil || h.host == nil || tr == nil || tr.Ref == "" || tr.Source != backend.Source {
		return
	}
	onRecent := h.route.Page == PagePlaylist && h.route.ID == backend.RecentID
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		err := h.state.ReportPlay(ctx, tr)
		h.postCurrent(gen, func() {
			if err != nil || onRecent {
				// The visible recent page already owns these rows; refreshing
				// on every track start would flash its skeleton.
				return
			}
			h.state.Catalog().Refresh(backend.RecentID)
		})
	}()
}

func (h *Home) RequestFavorite(tr pluginapi.Track, liked bool) {
	if h.state == nil || h.state.LikeBusy(tr.ID) {
		return
	}
	gen, ctx := h.state.Generation(), h.scope
	go func() {
		err := h.state.SetFavorite(ctx, &tr, liked)
		h.postCurrent(gen, func() {
			h.favoriteChanged()
			if err != nil {
				h.host.Toast("操作失败，请稍后再试")
				h.host.Invalidate()
				return
			}
			h.state.Catalog().FavoriteChanged(tr.ID, liked)
			h.host.Invalidate()
		})
	}()
}

func (h *Home) edgeSignal() *ui.Signal[uint64] {
	if h.edgeRevision == nil {
		h.edgeRevision = ui.NewSignal(uint64(0))
	}
	return h.edgeRevision
}

func (h *Home) setEdges(top, bottom bool) {
	if h.underTop == top && h.underBottom == bottom {
		return
	}
	h.underTop, h.underBottom = top, bottom
	revision := h.edgeSignal()
	revision.Set(revision.Peek() + 1)
}

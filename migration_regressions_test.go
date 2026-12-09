package fnmusic

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/pluginapi/lyrics"
	"github.com/waygu-music-plugin/sdk/pluginapi/paging"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

type playerBarTestHost struct {
	*plugintest.Host
	playback pluginapi.PlaybackControls
}

func (h playerBarTestHost) Playback() pluginapi.PlaybackControls { return h.playback }

type playerBarTestPlayback struct {
	pluginapi.PlaybackControls
	loading *ui.Signal[bool]
}

func (p playerBarTestPlayback) Loading() bool { return p.loading.Get() }

// The bottom bar clears its buffering message when the same song starts playing.
func TestPlayerBarClearsBufferingOnSameTrack(t *testing.T) {
	host := plugintest.NewHost(ID)
	host.Engine.Cue([]pluginapi.Track{{ID: 1, Name: "Track", Artists: []pluginapi.Artist{{Name: "Test Artist"}}}})
	loading := ui.NewSignal(true)
	h := NewHome(NewState(), playerBarTestHost{host, playerBarTestPlayback{host.Engine, loading}})
	tt := ui.NewTester(func() {
		h.pal = paletteFor(ui.Current().Theme())
		h.playerBar()
	}, 1200, 800)
	message := pluginapi.PlaybackLoadingText(h.host.Playback())
	if !tt.HasText(message) {
		t.Fatal("the bar did not show that the track was buffering")
	}

	host.Engine.Hold(time.Second)
	loading.Set(false)
	tt.Frame()
	if tt.HasText(message) || !tt.HasText("Test Artist") {
		t.Fatal("the bar kept showing the buffering message after the same track started playing")
	}
}

// Short card titles do not cause virtual rows to overlap while scrolling or resizing.
func TestCardRowsKeepTheirCoverHeight(t *testing.T) {
	h := NewHome(NewState(), plugintest.NewHost(ID))
	cards := make([]pluginapi.Playlist, 60)
	for i := range cards {
		cards[i] = pluginapi.Playlist{ID: int64(i + 1), Name: fmt.Sprintf("短%02d", i)}
	}
	pager := paging.New[pluginapi.Playlist](60, 0, nil, nil)
	tt := ui.NewTester(func() {
		h.pal = paletteFor(ui.Current().Theme())
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
			ui.Box().Style(style.Width(sidebarWidth))
			ui.Box().Style(style.Grow(1), style.BorderWidth(0, 0, 0, 1)).Children(func() {
				h.renderCards(pager, CardView{Title: "专辑", Art: func(p *ui.Painter, r ui.Rect, card *pluginapi.Playlist, radius float32) {
					drawGenreArt(p, r, card.Name, radius)
				}})
			})
		})
	}, 1200, 800)
	pager.Land(0, cards, 18000)
	tt.Frame()
	check := func() {
		t.Helper()
		var previous ui.Rect
		checked := 0
		for i := 0; i < len(cards); i += 4 {
			r, found := tt.Find(cards[i].Name)
			if !found || r.Y < 0 || r.Y+r.H > 800 {
				continue
			}
			if checked > 0 && r.Y < previous.Y+previous.H {
				t.Fatalf("card rows overlap: %v and %v", previous, r)
			}
			previous, checked = r, checked+1
		}
		if checked < 2 {
			t.Fatalf("only %d full rows visible", checked)
		}
	}
	check()
	tt.Scroll(ui.Point{X: 640, Y: 560}, 0, 380)
	tt.Advance(500 * time.Millisecond)
	check()
	// Both widths use four columns, so no row needs to be remounted.
	tt.Resize(1230, 800)
	check()
}

// Resizing an open track list changes its album column and keeps its rows clickable.
func TestTrackRowsRespondToWindowResize(t *testing.T) {
	h := NewHome(NewState(), plugintest.NewHost(ID))
	pager := paging.New[pluginapi.Track](12, 0, nil, nil)
	pager.Land(0, []pluginapi.Track{{ID: 1, Name: "Test song", Album: pluginapi.Album{ID: 2, Name: "Test album"}}}, 1)
	played := -1
	tt := ui.NewTester(func() {
		h.renderTracks(pager, TrackView{Title: "Tracks", ShowAlbum: true, OnPlay: func(i int) { played = i }})
	}, 1000, 800)
	if _, ok := tt.Find("Test album"); ok {
		t.Fatal("album column present in narrow window")
	}
	tt.Resize(1400, 800)
	if _, ok := tt.Find("Test album"); !ok {
		t.Fatal("album column did not appear after widening window")
	}
	tt.Resize(1000, 800)
	if _, ok := tt.Find("Test album"); ok {
		t.Fatal("album column did not disappear after narrowing window")
	}
	if err := tt.Click("Test song"); err != nil || played != 0 {
		t.Fatalf("resized row did not play its track: played=%d, err=%v", played, err)
	}
}

// Seeking from the last lyric while playing scrolls back to the clicked line.
func TestLyricsFollowSeekWhilePlaying(t *testing.T) {
	host := plugintest.NewHost(ID)
	host.Engine.Cue([]pluginapi.Track{{ID: 1, Name: "Track"}})
	host.Engine.Hold(19 * time.Second)
	h := NewHome(NewState(), host)
	lines := make([]lyrics.Line, 20)
	for i := range lines {
		lines[i] = lyrics.Line{At: time.Duration(i) * time.Second, Text: fmt.Sprintf("Line %02d", i)}
	}
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		scroll := ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).TrackScroll(state)
		h.timedLines(scroll, state, lines, linesStyle{size: 30, weight: 800, lineHeight: 1.25})
	}, 600, 400)
	tt.Advance(time.Second)
	before := state.Y()
	if err := tt.Click("Line 15"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if host.Engine.Position() != 15*time.Second || !host.Engine.Playing() || state.Y() >= before {
		t.Fatalf("seek while playing did not reveal lyric: position=%v, scroll=%v → %v", host.Engine.Position(), before, state.Y())
	}
}

// Switching to dark appearance repaints the open library in place.
func TestMainWindowFollowsAppearance(t *testing.T) {
	host := plugintest.Start(t, Registration())
	tt := ui.NewTester(host.Windows[pluginapi.MainWindow].Root, 1200, 800)
	before := tt.Image().RGBAAt(300, 100)
	tt.SetDark(true)
	if tt.Image().RGBAAt(300, 100) == before {
		t.Fatal("main background stayed light after a system appearance change")
	}
	tt.SetDark(false)
	if tt.Image().RGBAAt(300, 100) != before {
		t.Fatal("main background did not return to its initial appearance")
	}
}

// The bottom bar opens queue and lyrics after its initially empty player gets a track.
func TestPlayerBarOpensPanesAfterPlaybackStarts(t *testing.T) {
	host := plugintest.NewHost(ID)
	h := NewHome(NewState(), host)
	tt := ui.NewTester(func() {
		h.pal = paletteFor(ui.Current().Theme())
		h.playerBar()
	}, 1200, 800)
	host.Engine.Cue([]pluginapi.Track{{ID: 1, Name: "Track"}})
	tt.Frame()
	for _, tc := range []struct {
		button string
		pane   int
	}{{"播放队列", paneQueue}, {"歌词", h.lyricsPaneChosen()}} {
		h.setNowPlaying(false)
		if err := tt.Click(tc.button); err != nil {
			t.Fatal(err)
		}
		if !h.nowPlaying || h.npPane != tc.pane {
			t.Fatalf("%s: now playing=%v, pane=%d, want %d", tc.button, h.nowPlaying, h.npPane, tc.pane)
		}
	}
}

// An already liked track lights the bottom bar heart and unliking clears the same queued track.
func TestPlayerBarUsesFavoriteMetadataAndLocalChanges(t *testing.T) {
	host := plugintest.NewHost(ID)
	h := NewHome(NewState(), host)
	host.Engine.Cue([]pluginapi.Track{{ID: 1, Name: "Track", Fav: true}})
	tt := ui.NewTester(func() {
		h.pal = paletteFor(ui.Current().Theme())
		h.playerBar()
	}, 1200, 800)
	if _, ok := tt.Find("取消喜欢"); !ok {
		t.Fatal("a track already marked favorite did not light the heart")
	}
	h.state.SetLiked(1, false)
	h.favoriteChanged()
	tt.Frame()
	if _, ok := tt.Find("喜欢"); !ok {
		t.Fatal("the heart kept showing the stale favorite flag from the playback queue")
	}
}

type equalizerBarTestHost struct {
	*plugintest.Host
	available *ui.Signal[bool]
}

func (h equalizerBarTestHost) EqualizerAvailable() bool { return h.available.Get() }

// Enabling MPV after the bottom bar mounts makes the equalizer clickable.
func TestPlayerBarShowsEqualizerAfterMPVStarts(t *testing.T) {
	active := ui.NewSignal(false)
	host := equalizerBarTestHost{plugintest.NewHost(ID), active}
	h := NewHome(NewState(), host)
	tt := ui.NewTester(func() {
		h.pal = paletteFor(ui.Current().Theme())
		h.playerBar()
	}, 1200, 800)
	active.Set(true)
	tt.Frame()
	if err := tt.Click("图形均衡器 (EQ)"); err != nil {
		t.Fatal(err)
	}
	if !h.eqOpen.Get() {
		t.Fatal("the equalizer panel did not open")
	}
	active.Set(false)
	tt.Frame()
	if h.eqOpen.Get() {
		t.Fatal("the equalizer panel stayed open after MPV was disabled")
	}
}

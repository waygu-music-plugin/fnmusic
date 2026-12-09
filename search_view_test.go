package fnmusic

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/pluginapi/paging"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

// Opening search starts its first song request and a retry makes the result playable.
func TestSearchStartsSongPageAndRetries(t *testing.T) {
	home := NewHome(NewState(), nopHost{})
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	posted := make(chan func(), 2)
	attempts := 0
	songs := paging.NewScoped(ctx, 20, 0, func(fn func()) { posted <- fn }, func(_ context.Context, _ int) ([]pluginapi.Track, int, error) {
		attempts++
		if attempts == 1 {
			return nil, 0, errors.New("search service unavailable")
		}
		return []pluginapi.Track{{ID: 1, Name: "Search result"}}, 1, nil
	})
	played := -1
	view := SearchView{Play: func(i int) { played = i }}
	tt := ui.NewTester(func() {
		home.renderSearch(SearchResults{Query: "search", Songs: songs}, view)
	}, 1200, 800)
	landRequest := func(when string) {
		t.Helper()
		select {
		case apply := <-posted:
			apply()
			tt.Frame()
		case <-ctx.Done():
			t.Fatalf("the song request did not complete %s", when)
		}
	}
	landRequest("after opening search")
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	landRequest("after clicking retry")
	if err := tt.Click("Search result"); err != nil {
		t.Fatal(err)
	}
	if played != 0 {
		t.Fatalf("clicking the result played row %d, want 0", played)
	}
}

// A pending album search does not keep an already loaded song behind the search skeleton.
func TestSearchShowsSongsWhileCardsLoad(t *testing.T) {
	home := NewHome(NewState(), nopHost{})
	songs := paging.New[pluginapi.Track](20, 0, nil, nil)
	albums := paging.New[pluginapi.Playlist](20, 0, nil, nil)
	var played int
	tt := ui.NewTester(func() {
		home.renderSearch(SearchResults{Query: "search", Songs: songs, Albums: albums}, SearchView{
			Play: func(int) { played++ },
		})
	}, 1200, 800)
	songs.Land(0, []pluginapi.Track{{ID: 1, Name: "Search result"}}, 1)
	tt.Frame()
	if err := tt.Click("Search result"); err != nil {
		t.Fatal(err)
	}
	albums.Land(0, []pluginapi.Playlist{{ID: 2, Name: "Matching album"}}, 1)
	tt.Frame()
	if _, ok := tt.Find("Matching album"); !ok {
		t.Fatal("the album did not appear after its request completed")
	}
	if err := tt.Click("Search result"); err != nil {
		t.Fatal(err)
	}
	if played != 2 {
		t.Fatalf("played %d times, want 2", played)
	}
}

// A query submitted during sign-in starts once the session is ready.
func TestSearchSubmittedDuringConnection(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data string
		switch r.URL.Path {
		case "/music/api/v1/user/password-login":
			data = `{"userToken":"session"}`
		case "/music/api/v1/search/track":
			data = `{"total":1,"list":[{"guid":"song","title":"Matching song","format":"flac"}]}`
		default:
			data = `{"total":0,"list":[]}`
		}
		_, _ = io.WriteString(w, `{"code":0,"data":`+data+`}`)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	posted := make(chan func(), 8)
	host := plugintest.NewHost(ID)
	state := NewState()
	state.SetPost(func(fn func()) { posted <- fn })
	state.activate(ctx)
	state.beginConnect()
	home := NewHome(state, host)
	tt := ui.NewTester(home.mainWindow, 1200, 800)
	if err := tt.Click("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Matching")
	tt.Key(0, ui.KeyEnter)
	client, err := backend.New(backend.Config{Address: server.URL, Username: "listener", PassHash: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.Attach(client); err != nil {
		t.Fatal(err)
	}
	home.publishConnection()
	tt.Frame()

	for {
		if _, ok := tt.Find("Matching song"); ok {
			break
		}
		select {
		case apply := <-posted:
			apply()
			tt.Frame()
		case <-ctx.Done():
			t.Fatal("the query submitted during sign-in did not load after connecting")
		}
	}
	if err := tt.Click("Matching song"); err != nil {
		t.Fatal(err)
	}
	if track := host.Engine.Current(); track == nil || track.Ref != "song" {
		t.Fatalf("selecting the search result did not play it: %v", track)
	}
}

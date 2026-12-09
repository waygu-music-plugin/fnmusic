package fnmusic

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/pluginapi/paging"
)

// With NM_FRAMES set, saves album cards whose covers are missing.
func TestFnmusicAlbumPlaceholderFrame(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	h := NewHome(NewState(), nopHost{})
	p := paging.New[pluginapi.Playlist](60, 0, nil, nil)
	p.Land(0, []pluginapi.Playlist{
		{ID: 1, Name: "无封面专辑"},
		{ID: 2, Name: "另一张无封面专辑"},
	}, 2)
	tt := ui.NewTester(func() {
		c := ui.Current()
		t := *c.Theme()
		h.pal = paletteFor(&t)
		h.renderCards(p, CardView{
			Title: "专辑",
			Header: func() {
				ui.Text("专辑").Style(s.FontSize(30), s.FontWeight(700), s.Margin(0, 0, 18, 0))
			},
			Placeholder: iconNote,
		})
	}, 1200, 800)
	tt.Frame()
	f, _ := os.Create(filepath.Join(dir, "loaded-fnmusic-album-placeholder.png"))
	png.Encode(f, tt.Image())
	f.Close()
}

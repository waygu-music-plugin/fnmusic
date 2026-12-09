package fnmusic

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
	"github.com/waygu-music-plugin/sdk/plugintest"
)

type solidCover struct{ b *ui.Bitmap }

func (c solidCover) Bitmap() *ui.Bitmap { return c.b }
func (solidCover) Blurred() *ui.Bitmap  { return nil }
func (solidCover) Tint() style.Color    { return style.Transparent }
func (solidCover) Failed() bool         { return false }

// Advancing the queue slides the old cover away before removing it.
func TestCoverMovesOutAsNextTrackPlays(t *testing.T) {
	host := plugintest.NewHost(ID)
	host.Engine.Cue([]pluginapi.Track{{ID: 1}, {ID: 2}, {ID: 3}})
	host.Engine.Hold(0)
	h := NewHome(NewState(), host)
	solid := func(col color.RGBA) solidCover {
		img := image.NewRGBA(image.Rect(0, 0, 120, 120))
		draw.Draw(img, img.Bounds(), image.NewUniform(col), image.Point{}, draw.Src)
		return solidCover{ui.NewBitmap(img)}
	}
	red := solid(color.RGBA{R: 255, A: 255})
	green := solid(color.RGBA{G: 255, A: 255})
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(30, 0, 0, 150), style.Background(style.RGB(0, 0, 0)), style.Height(style.Fill)).Children(func() {
			h.nowPlayingCover(func() pluginapi.DecodedArtwork {
				if host.Engine.Current().ID == 1 {
					return red
				}
				return green
			}, func() float32 { return 120 })
		})
	}, 400, 200)
	countRedAtLeft := func() (n int) {
		im := tt.Image()
		for x := 91; x < 148; x++ {
			c := im.RGBAAt(x, 86)
			if int(c.R) > int(c.G)+30 && int(c.R) > int(c.B)+30 {
				n++
			}
		}
		return n
	}
	if n := countRedAtLeft(); n != 0 {
		t.Fatalf("red outside the cover before switching: %d", n)
	}
	host.Engine.Next()
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if n := countRedAtLeft(); n == 0 {
		t.Fatal("the outgoing cover did not slide to the left")
	}
	tt.Advance(time.Second)
	if n := countRedAtLeft(); n != 0 {
		t.Fatalf("the outgoing cover did not disappear: %d", n)
	}
}

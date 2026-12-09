package fnmusic

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/desktop"
)

func (h *Home) desktopSettings() {
	c := ui.Current()
	desktop.ShowHostToasts(h.host)
	p := paletteFor(c.Theme())
	desktop.PreferencesView(h.host, desktop.PreferencesViewOptions{
		Background: p.bg, Muted: p.muted, Border: p.hairline,
		LyricsPreset:  func() style.Color { return h.desktopLyricsPreset(h.host.DesktopLyricsState().Color) },
		EqualizerIcon: iconEqualizer,
	})
}

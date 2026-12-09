package fnmusic

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (h *Home) searchField(placeholder string, submit func(string)) {
	p := paletteFor(ui.Current().Theme())
	search := ui.NewSignal(h.search)
	history := ui.NewSignalFunc(h.host.GlobalSearchHistory(), slices.Equal)
	focused := ui.NewSignal(false)
	perform := func(q string) {
		if q = strings.TrimSpace(q); q != "" {
			h.search = q
			h.host.RememberGlobalSearch(q)
			history.Set(h.host.GlobalSearchHistory())
			submit(q)
		}
	}
	field := ui.Row().Style(
		s.Height(32), s.Padding(0, 10), s.Gap(7), s.Radius(9), s.Align(s.Center), s.Margin(0, 0, 14, 0),
		s.BorderWidth(1), s.Dynamic(func() s.Attr {
			if focused.Get() {
				return s.Of(s.Background(p.bg), s.BorderColor(p.accent.Alpha(.6)),
					s.Shadow(s.BoxShadow{Spread: 3, Color: p.accent.Alpha(.25)}))
			}
			return s.Of(s.Background(p.hover), s.BorderColor(p.hairline))
		}),
	)
	field.Children(func() {
		ui.Icon(iconSearchField).Style(s.Width(14), s.Height(14), s.TextColor(p.muted))
		cb := ui.ComboboxBase(search)
		input := cb.Input.Placeholder(placeholder).OnSubmit(func() {
			cb.Close()
			perform(search.Get())
		})
		input.Element.Key("search").Ref(&h.searchInput).Label("搜索").
			Style(s.FontSize(13), s.Grow(1), s.MinWidth(0)).OnFocus(func(on bool) {
			focused.Set(on)
			if on {
				history.Set(h.host.GlobalSearchHistory())
			}
		})
		ui.Watch(search.Get, func(value, _ string) { h.search = value })
		cb.Popup(func(panel ui.Element) {
			panel.Style(s.Width(360), s.Padding(6), s.Radius(12), s.Background(p.bg),
				s.BorderWidth(1), s.BorderColor(p.hairline),
				s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Spread: -4, Color: s.RGBA(0, 0, 0, .2)}))
			option := func(key, value, label string, query bool) {
				cb.Item(value).Key(key).Label(label).
					Style(s.MinHeight(36), s.Padding(6, 10), s.Gap(10), s.Radius(7), s.Align(s.Center),
						s.Checked(s.Background(p.hover))).
					OnClick(func() { perform(value) }).
					Children(func() {
						ui.Icon(iconSearchField).Style(s.Width(13), s.Height(13), s.TextColor(p.muted))
						line := ui.Text(label).Style(s.FontSize(13), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
						if query {
							line.Style(s.FontWeight(500))
						}
					})
			}
			query := func() string { return strings.TrimSpace(search.Get()) }
			ui.Show(func() bool { return query() == "" }, func() {
				ui.Show(func() bool { return len(history.Get()) != 0 }, func() {
					ui.Row().Style(s.Padding(2, 4, 2, 10), s.Align(s.Center)).Children(func() {
						ui.Text("搜索历史").Style(s.FontSize(12), s.TextColor(p.muted), s.Grow(1))
						iconButton(iconClearHistory, 14, p.muted, "清空搜索历史").KeepFocus().OnClick(func() {
							h.host.ClearSearchHistory()
							history.Set(nil)
						})
					})
					ui.For(history.Get, func(entry string) string { return entry }, func(entry string) {
						option("history:"+entry, entry, entry, false)
					})
				})
			}, func() {
				ui.DynamicOn(query, func(q string) { option("query", q, "搜索“"+q+"”", true) })
			})
		}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 8})
	})
}

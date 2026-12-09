package fnmusic

import (
	"context"
	"errors"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) roamSkeleton() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40, 40, 100, 40), s.Gap(12)).Children(func() {
		textBone(30, 1.2).Style(s.Width(90))
		textBone(14, 1.3).Style(s.Width(s.Percent(58)))
		bone(18).Style(s.Width(112), s.Height(36))
	})
}

func (h *Home) roamPage() {
	playback := h.host.Playback()
	on := func() bool { return playback != nil && playback.Radio() == "fnmusic-roam" }
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40, 40, 100, 40), s.Gap(12)).Children(func() {
		ui.Text("漫游").Style(s.FontSize(30), s.FontWeight(700))
		ui.Text("由 NAS 随机挑选曲库歌曲，一首接一首播放。").Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))

		ui.Show(on, func() {
			ui.DynamicOn(playback.Current, func(tr *pluginapi.Track) {
				if tr != nil {
					ui.Text("正在播放：" + tr.Name + " · " + tr.ArtistNames()).Style(s.FontSize(14))
				}
			})
			actionPill("stop-fnmusic-roam", iconX, "退出漫游", false).OnClick(playback.EndRadio)
		}, func() {
			actionPill("start-fnmusic-roam", iconRadio, "开始漫游", true).OnClick(func() {
				gen, ctx := h.state.Generation(), h.scope
				go func() {
					tr, err := h.state.StartRoam(ctx)
					h.postCurrent(gen, func() {
						if err != nil {
							h.state.SetError(err)
							return
						}
						if p := h.host.Player(); p != nil {
							p.PlayRadio("fnmusic-roam", []pluginapi.Track{tr}, func(request context.Context, _ pluginapi.QueueFeedCursor, got func([]pluginapi.Track, error)) {
								go func() {
									next, nextErr := h.state.NextRoam(request)
									h.host.Post(func() {
										if request.Err() != nil {
											return
										}
										if h.state.Generation() != gen {
											got(nil, nil)
											return
										}
										if nextErr == nil {
											got([]pluginapi.Track{next}, nil)
										} else {
											if !errors.Is(nextErr, context.Canceled) {
												h.state.SetError(nextErr)
											}
											got(nil, nextErr)
										}
									})
								}()
							})
						}
					})
				}()
			})
		})
	})
}

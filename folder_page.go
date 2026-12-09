package fnmusic

// Feiniu folder pages. The libraries and each folder in them are pages of
// their own, drawn like the upstream lists: a header with the folder's tile,
// its path and the play buttons, then its folders and songs as list rows.

import (
	"fmt"
	"path"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
	"github.com/waygu-music-plugin/sdk/pluginapi"
)

func (h *Home) folderPage() {
	if h.state == nil || !h.state.FolderViewEnabled() {
		h.route = Route{Page: PageLibrary}
		h.listPage()
		return
	}
	f := h.syncFolders()
	h.ensureFolderRoots()
	folder := h.route.Query
	ui.DynamicOn(f.view.Get, func(uint64) {
		if folder == "" {
			h.folderRootsPage(f)
			return
		}
		h.folderContentPage(f, folder)
	})
}

// folderRootsPage lists the libraries, the top of the folders.
func (h *Home) folderRootsPage(f *folderViewState) {
	if f.rootsErr != nil {
		h.folderMessage("音乐库加载失败，请稍后重试", func() { h.refreshFolder("") })
		return
	}
	if f.roots == nil {
		h.folderRootsSkeleton()
		return
	}
	roots := make([]backend.SharedLibrary, 0, len(f.roots))
	for _, root := range f.roots {
		if strings.TrimSpace(root.Path) != "" {
			roots = append(roots, root)
		}
	}
	h.pageList("fnmusic-folder-roots", f.listState(""), len(roots)+1, func(i int) {
		if i == 0 {
			ui.Column().Style(s.Padding(0, 12, 0, 12)).Children(func() {
				h.cardsHeader("文件夹", len(roots))

				if len(roots) == 0 {
					ui.Text("飞牛音乐还没有设置音乐库").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				}
			})
			return
		}
		root := roots[i-1]
		node := backend.FolderNode{Name: f.rootName(root), Path: strings.TrimRight(root.Path, "/")}
		h.folderRow(node, folderRootNote(root), root.AccessStatus == 0)
	})
}

func folderRootNote(root backend.SharedLibrary) string {
	switch root.AccessStatus {
	case 0:
		return root.Path
	case 1:
		return "目录不存在"
	case 2:
		return "没有访问权限"
	default:
		return "尚未授权"
	}
}

// folderContentPage shows one folder: its folders first, then its songs.
func (h *Home) folderContentPage(f *folderViewState, folderPath string) {
	h.loadFolderPage(folderPath)
	page, ok := f.pages[folderPath]
	if !ok {
		if f.errs[folderPath] != nil {
			h.folderMessage("文件夹加载失败，请稍后重试", func() { h.refreshFolder(folderPath) })
			return
		}
		h.folderContentSkeleton()
		return
	}
	tracks := make([]pluginapi.Track, len(page.Tracks))
	for i, item := range page.Tracks {
		tracks[i] = item.Track
	}
	rows := 1 + len(page.Folders) + len(page.Tracks)
	list := h.pageList("fnmusic-folder-"+folderPath, f.listState(folderPath), rows, func(i int) {
		if i == 0 {
			h.folderHeader(f, page)
			return
		}
		i--
		if i < len(page.Folders) {
			node := page.Folders[i]
			note := fmt.Sprintf("%d 项", node.ItemCount)
			if node.IsAdminDeleted {
				note = "已移到回收站"
			}
			h.folderRow(node, note, true)
			return
		}
		i -= len(page.Folders)
		item := page.Tracks[i]
		tr := item.Track
		row := tr

		h.trackRow(i, &row, TrackView{
			OnPlay: func(at int) {
				if p := h.host.Player(); p != nil {
					p.PlayQueue(tracks, at)
				}
			},
			Menu:      func(m *ui.Menu, t *pluginapi.Track, _ int64) { h.folderTrackMenu(m, t, item) },
			Liked:     h.state.Liked,
			Favorite:  h.RequestFavorite,
			ShowAlbum: true,
		})
	})
	locate := func() {
		if f.locatePath != folderPath || f.locateGUID == "" {
			return
		}
		guid := f.locateGUID
		f.locatePath, f.locateGUID = "", ""
		for i, item := range page.Tracks {
			if item.Track.Ref == guid {
				list.ScrollTo(1+len(page.Folders)+i, s.Center)
				return
			}
		}
		h.host.Toast("该文件夹中没有找到这首歌曲")
	}
	locate()
	ui.Watch(f.locateRequest.Get, func(uint64, uint64) { locate() })
}

func (h *Home) folderContentSkeleton() {
	h.platformTrackSkeleton(TrackView{
		ShowAlbum:      true,
		HeaderSkeleton: h.folderHeaderSkeleton,
	})
}

// folderHeaderSkeleton reserves the breadcrumbs and folder actions without
// exposing their labels before the folder is ready.
func (h *Home) folderHeaderSkeleton() {
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 12, 26, 12)).Children(func() {
		bone(14).Style(s.Width(212), s.Height(212))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			textBone(12, 1.3).Style(s.Width(120))
			textBone(30, 1.2).Style(s.Width(s.Percent(48)))
			textBone(13, 1.3).Style(s.Width(180))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				bone(18).Style(s.Width(92), s.Height(36))
				bone(18).Style(s.Width(120), s.Height(36))
				bone(17).Style(s.Width(34), s.Height(34))
				ui.Box().Style(s.Grow(1))
				bone(15).Style(s.Height(30), s.Width(76))
			})
		})
	})
}

// folderHeader is the folder's tile, its path, name and contents, and the
// buttons that play it, as a playlist's header.
func (h *Home) folderHeader(f *folderViewState, page backend.FolderPage) {
	name := strings.TrimSpace(page.Name)
	if name == "" {
		name = path.Base(page.Path)
	}
	if root, ok := f.folderRoot(page.Path); ok && strings.TrimRight(root.Path, "/") == page.Path {
		name = f.rootName(root)
	}
	ui.Row().Style(s.Gap(28), s.Align(s.End), s.Padding(0, 12, 26, 12)).Children(func() {
		folderTile(212, 14, 72).Style(s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: s.RGBA(0, 0, 0, 0.18)}))
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			h.folderCrumbBar(f, page.Path)
			ui.Text(name).Style(s.FontSize(30), s.FontWeight(800), s.LetterSpacing(-0.6), s.MaxLines(2), s.LineHeight(1.2))
			meta := []string{}
			if n := len(page.Folders); n > 0 {
				meta = append(meta, fmt.Sprintf("%d 个文件夹", n))
			}
			if n := len(page.Tracks); n > 0 {
				meta = append(meta, fmt.Sprintf("%d 首", n))
			}
			if len(meta) == 0 {
				meta = append(meta, "空文件夹")
			}
			if f.loading[page.Path] {
				meta = append(meta, "正在刷新…")
			}
			ui.Text(strings.Join(meta, " · ")).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Gap(10), s.Margin(10, 0, 0, 0), s.Align(s.Center)).Children(func() {
				actionPill("fnmusic-folder-play", iconPlay, "播放", true).OnClick(func() {
					h.playFolders([]string{page.Path}, false)
				})
				actionPill("fnmusic-folder-shuffle", iconShuffle, "随机播放", false).OnClick(func() {
					h.playFolders([]string{page.Path}, true)
				})
				h.moreButton("fnmusic-folder-more", func(m *ui.Menu) { h.folderMenu(m, page.Path, false, true) })
				ui.Box().Style(s.Grow(1))
				h.folderSortButton(f)
			})
		})
	})
}

// folderCrumbBar names the folders over this one; each opens its folder.
func (h *Home) folderCrumbBar(f *folderViewState, folderPath string) {
	crumbs := append([]folderCrumb{{Name: "文件夹"}}, f.folderCrumbs(folderPath)...)
	ui.Row().Style(s.Gap(4), s.Align(s.Center), s.MinWidth(0)).Children(func() {

		for i, crumb := range crumbs {
			if i > 0 {
				ui.Text("›").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			}
			b := ui.ButtonBase().Key("fnmusic-folder-crumb-"+crumb.Path).FocusRing(false).Label(crumb.Name).Style(s.Shrink(1), s.MinWidth(0))
			b.Children(func() {
				ui.Text(crumb.Name).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.Accent),
					s.GroupHover(s.TextColor(s.Palette.Text)), s.SingleLine(true))
			})
			b.OnClick(func() {
				h.openFolder(crumb.Path)
			})
		}
	})
}

// folderSortButton orders the folders and songs; the menu marks the order.
func (h *Home) folderSortButton(f *folderViewState) {
	b := ui.ButtonBase().Key("fnmusic-folder-sort").Style(s.Height(30), s.Padding(0, 12, 0, 12), s.Radius(999), s.Gap(6), s.Align(s.Center)).FocusRing(false).Label("排序")

	b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(.06))))
	b.Children(func() {
		ui.Text(folderSortLabel(f.sort)).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
		ui.Text("⌄").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
	b.Menu(func(m *ui.Menu) {
		for _, sort := range backend.FolderSortValues() {
			m.Item(folderSortLabel(sort)).Checked(sort == f.sort).OnClick(func() {
				h.setFolderSort(sort)
			})
		}
	})
}

// folderRow is a folder in a list: it opens on a click, plays from its
// button, and its menu plays, adds or removes it.
func (h *Home) folderRow(node backend.FolderNode, note string, open bool) {
	row := ui.ButtonBase().Key("fnmusic-folder-row-"+node.Path).Style(s.Height(54), s.Padding(0, 12, 0, 12), s.Gap(14), s.Radius(10), s.Align(s.Center)).FocusRing(false).Label(node.Name)

	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)
	if open {
		bg := ui.AnimateColorTo(func() s.Color {
			if hovered.Get() {
				return s.Palette.Text.Alpha(.05)
			}
			return s.Transparent
		}, ui.Animation{Duration: 100 * time.Millisecond})
		row.Style(s.Background(bg.Get))
	}
	if !open || node.IsAdminDeleted {

		row.Style(ui.LiveOpacity(0.5))
	}
	if open {
		row.ContextMenu(func(m *ui.Menu) { h.folderMenu(m, node.Path, node.IsAdminDeleted, false) })
	}
	row.Children(func() {
		ui.Box().Style(s.Width(26))
		folderTile(38, 6, 18)
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(node.Name).Style(s.FontSize(14), s.FontWeight(500), s.SingleLine(true))
			ui.Text(note).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Box().Style(s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center)).Children(func() {

			ui.Show(func() bool { return hovered.Get() && open && !node.IsAdminDeleted }, func() {
				play := ui.ButtonBase().Key("play").Style(s.Width(30), s.Height(30), s.Radius(999), s.Align(s.Center), s.Justify(s.Center)).FocusRing(false).Label("播放")

				play.Style(s.Hover(s.Background(s.Palette.Text.Alpha(.08))))
				play.Children(func() { ui.Icon(iconPlay).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Text)) })
				play.OnClick(func() {
					h.playFolders([]string{node.Path}, false)
				})
			})
		})
		ui.Text("›").Style(s.FontSize(18), s.TextColor(s.Palette.TextMuted), s.Width(44), s.TextAlign(s.End))
	})

	row.OnClick(func() {
		if open && !node.IsAdminDeleted {
			h.openFolder(node.Path)
		}
	})
}

// folderTile stands for a folder where a cover would be.
func folderTile(size, radius, icon float32) ui.Element {

	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(radius), s.Background(s.Palette.Accent.Alpha(0.12)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Icon(iconFolder).Style(s.Width(icon), s.Height(icon), s.TextColor(s.Palette.Accent))
	})
}

func (h *Home) folderMenu(m *ui.Menu, folderPath string, deleted, current bool) {
	if deleted {
		m.Item("恢复文件夹").OnClick(func() {
			h.recoverFolders([]string{folderPath})
		})
		return
	}
	if !current {
		m.Item("播放").OnClick(func() {
			h.playFolders([]string{folderPath}, false)
		})
		m.Item("随机播放").OnClick(func() {
			h.playFolders([]string{folderPath}, true)
		})
		m.Separator()
	}
	m.Submenu("全部添加到歌单", func(sub *ui.Menu) {
		for _, pl := range h.state.personalPlaylists() {
			sub.Item(pl.Name).OnClick(func() {
				h.addFolderToPlaylist(folderPath, pl)
			})
		}
	})
	m.Item("复制路径").OnClick(func() {
		h.host.CopyText(folderPath)
	})
	if current {
		m.Item("刷新").OnClick(func() {
			h.refreshFolder(folderPath)
		})
		return
	}
	m.Separator()
	m.Item("移到回收站").OnClick(func() {
		h.deleteFolders([]string{folderPath}, false)
	})
}

func (h *Home) folderTrackMenu(m *ui.Menu, tr *pluginapi.Track, item backend.FolderTrack) {
	h.trackMenu(m, tr, 0)
	m.Separator()

	if item.Path != "" {
		m.Item("复制文件路径").OnClick(func() {
			h.host.CopyText(item.Path)
		})
	}

	if item.IsAdminDeleted {
		m.Item("恢复歌曲").OnClick(func() {
			h.recoverTracks([]string{tr.Ref})
		})
	} else {
		m.Item("移到回收站").OnClick(func() { h.deleteTracks([]string{tr.Ref}, false) })
	}
}

// folderRootsSkeleton is the libraries' page while they load: its title,
// and rows of blocks shaped as folderRow's.
func (h *Home) folderRootsSkeleton() {

	h.pageList("fnmusic-folder-roots-loading", nil, 5, func(i int) {
		if i == 0 {
			ui.Column().Style(s.Padding(0, 12, 0, 12), s.Gap(4), s.Margin(0, 0, 18, 0)).Children(func() {
				textBone(30, 1.2).Style(s.Width(s.Percent(36)))
				textBone(13, 1.3).Style(s.Width(52))
			})
			return
		}
		ui.Row().Style(s.Height(54), s.Padding(0, 12, 0, 12), s.Gap(14), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(26))
			bone(6).Style(s.Width(38), s.Height(38))
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(3)).Children(func() {

				textBone(14, 1.3).Style(s.Width(s.Percent([]float32{22, 30, 18, 26}[i%4])))

				textBone(12.5, 1.3).Style(s.Width(s.Percent([]float32{40, 34, 46, 38}[i%4])))
			})
			ui.Box().Style(s.Width(32), s.Height(32))
			ui.Row().Style(s.Width(44), s.Justify(s.End)).Children(func() {
				textBone(18, 1.3).Style(s.Width(10))
			})
		})
	})
}

func (h *Home) folderMessage(msg string, retry func()) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		ui.Text(msg).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))

		if retry != nil {
			actionPill("fnmusic-folder-retry", iconReload, "重试", false).OnClick(func() {
				retry()
			})
		}
	})
}

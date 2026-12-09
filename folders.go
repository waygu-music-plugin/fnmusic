package fnmusic

import (
	"path"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/waygu-music-plugin/sdk/pluginapi"

	backend "github.com/waygu-music-plugin/fnmusic/internal/client"
)

// folderViewState is the Feiniu-only state of the folder pages. Each folder
// is a page of its own, at Route{Page: PageFolders, Query: its path}, so back
// and forward walk the folders as they walk any other page. A folder's
// contents are cached by its path and asked for when it is first shown.
type folderViewState struct {
	home *Home

	generation    uint64
	sortRevision  uint64
	view          *ui.Signal[uint64]
	locateRequest *ui.Signal[uint64]
	roots         []backend.SharedLibrary
	rootNames     map[string]string
	rootsBusy     bool
	rootsErr      error
	pages         map[string]backend.FolderPage
	loading       map[string]bool
	errs          map[string]error
	lists         map[string]*ui.ScrollState
	sort          string
	locatePath    string
	locateGUID    string
}

func newFolderViewState(h *Home) *folderViewState {
	f := &folderViewState{
		home: h, sort: backend.SortFolderTitleAsc,
		view: ui.NewSignal(uint64(0)), locateRequest: ui.NewSignal(uint64(0)),
	}
	f.reset(0)
	return f
}

func (h *Home) folderState() *folderViewState {
	if h == nil {
		return nil
	}
	if h.folders == nil {
		h.folders = newFolderViewState(h)
	}
	return h.folders
}

func (f *folderViewState) reset(gen uint64) {
	if f == nil {
		return
	}
	f.generation = gen
	f.roots, f.rootNames, f.rootsBusy, f.rootsErr = nil, nil, false, nil
	f.pages = map[string]backend.FolderPage{}
	f.loading = map[string]bool{}
	f.errs = map[string]error{}
	f.lists = map[string]*ui.ScrollState{}
	f.locatePath, f.locateGUID = "", ""
}

func (f *folderViewState) publish() { f.view.Update(func(n uint64) uint64 { return n + 1 }) }

// syncFolders drops what an earlier session loaded.
func (h *Home) syncFolders() *folderViewState {
	f := h.folderState()
	if f == nil || h.state == nil {
		return f
	}
	if gen := h.state.Generation(); f.generation != gen {
		f.reset(gen)
	}
	return f
}

// listState keeps each folder's scroll position, so going back to a folder
// lands where it was left.
func (f *folderViewState) listState(key string) *ui.ScrollState {
	if st := f.lists[key]; st != nil {
		return st
	}
	st := ui.NewScrollState()
	f.lists[key] = st
	return st
}

func (h *Home) ensureFolderRoots() {
	f := h.syncFolders()
	if f == nil || h.state == nil || !h.state.Connected() || !h.state.FolderViewEnabled() {
		return
	}
	if f.rootsBusy || f.roots != nil || f.rootsErr != nil {
		return
	}
	client := h.state.Client()
	if client == nil {
		return
	}
	f.rootsBusy = true
	gen, scoped := f.generation, client.WithContext(h.scope)
	go func() {
		var dirs []backend.AuthorizedDirectory
		done := make(chan struct{})
		go func() {
			dirs, _ = scoped.AuthorizedDirectories()
			close(done)
		}()
		roots, err := scoped.SharedLibraries()
		<-done
		h.postCurrent(gen, func() {
			f.rootsBusy = false
			defer f.publish()
			if err != nil {
				f.rootsErr = err
				return
			}
			if roots == nil {
				roots = []backend.SharedLibrary{}
			}
			f.roots, f.rootNames = roots, rootNames(dirs)
		})
	}()
}

func (h *Home) loadFolderPage(folderPath string) {
	f := h.syncFolders()
	if f == nil || h.state == nil || folderPath == "" || f.loading[folderPath] || f.errs[folderPath] != nil {
		return
	}
	if _, ok := f.pages[folderPath]; ok {
		return
	}
	client := h.state.Client()
	if client == nil {
		return
	}
	gen, scoped := f.generation, client.WithContext(h.scope)
	f.loading[folderPath] = true
	sort, revision := backend.ParseFolderSort(f.sort), f.sortRevision
	go func() {
		page, err := scoped.FolderPage(folderPath, sort)
		h.postCurrent(gen, func() {
			if f.sortRevision != revision {
				return
			}
			delete(f.loading, folderPath)
			defer f.publish()
			if err != nil {
				f.errs[folderPath] = err
				return
			}
			if page.Path == "" {
				page.Path = folderPath
			}
			delete(f.errs, folderPath)
			f.pages[folderPath] = page
		})
	}()
}

// refreshFolder asks for a folder's contents again, keeping what shows until
// they come.
func (h *Home) refreshFolder(folderPath string) {
	f := h.syncFolders()
	if f == nil {
		return
	}
	if folderPath == "" {
		f.roots, f.rootNames, f.rootsErr = nil, nil, nil
		h.ensureFolderRoots()
	} else {
		delete(f.errs, folderPath)
		old, had := f.pages[folderPath]
		delete(f.pages, folderPath)
		h.loadFolderPage(folderPath)
		if had {
			// The old contents stay on screen while the new ones load.
			f.pages[folderPath] = old
			f.loading[folderPath] = true
		}
	}
	f.publish()
}

// setFolderSort orders every folder anew; the cached ones are dropped.
func (h *Home) setFolderSort(sort string) {
	f := h.syncFolders()
	if f == nil || f.sort == sort {
		return
	}
	f.sort = sort
	f.sortRevision++
	f.loading = map[string]bool{}
	f.pages = map[string]backend.FolderPage{}
	f.errs = map[string]error{}
	h.rememberSort(sortKeyFolders, sort)
	f.publish()
}

// locateTrack looks up the song's parent without blocking the view.
func (h *Home) locateTrack(tr *pluginapi.Track) {
	if h == nil || h.state == nil || tr == nil || tr.Ref == "" || !h.state.FolderViewEnabled() {
		return
	}
	client := h.state.Client()
	if client == nil {
		return
	}
	h.locateGen++
	request, gen, guid, route := h.locateGen, h.state.Generation(), tr.Ref, h.route
	scoped, ctx := client.WithContext(h.scope), h.scope
	go func() {
		filePath, err := scoped.TrackPath(guid)
		h.postCurrent(gen, func() {
			if ctx.Err() != nil || request != h.locateGen || h.route != route {
				return
			}
			if err != nil || !strings.HasPrefix(filePath, "/") || path.Base(filePath) == "." || path.Base(filePath) == "/" {
				h.host.Toast("无法定位歌曲文件夹，请检查歌曲是否可用")
				return
			}
			folder := path.Dir(filePath)
			f := h.syncFolders()
			f.locatePath, f.locateGUID = folder, guid
			f.locateRequest.Set(request)
			h.openFolder(folder)
		})
	}()
}

// openFolder shows a folder as a page of its own.
func (h *Home) openFolder(folderPath string) {
	h.navigate(Route{Page: PageFolders, Query: folderPath})
}

// folderRoot is the library a folder is in.
func (f *folderViewState) folderRoot(folderPath string) (backend.SharedLibrary, bool) {
	var best backend.SharedLibrary
	found := false
	for _, root := range f.roots {
		p := strings.TrimRight(root.Path, "/")
		if p == "" {
			continue
		}
		if (folderPath == p || strings.HasPrefix(folderPath, p+"/")) && len(p) > len(strings.TrimRight(best.Path, "/")) {
			best, found = root, true
		}
	}
	return best, found
}

func rootName(root backend.SharedLibrary) string {
	if name := strings.TrimSpace(root.Name); name != "" {
		return name
	}
	return path.Base(strings.TrimRight(root.Path, "/"))
}

func (f *folderViewState) rootName(root backend.SharedLibrary) string {
	if name := strings.TrimSpace(root.Name); name != "" {
		return name
	}
	if f != nil {
		if name := f.rootNames[rootPathKey(root.Path)]; name != "" {
			return name
		}
	}
	return rootName(root)
}

// folderCrumb is one folder over the one shown, from its library down.
type folderCrumb struct{ Name, Path string }

// folderCrumbs are the folders over folderPath, its library first.
func (f *folderViewState) folderCrumbs(folderPath string) []folderCrumb {
	root, ok := f.folderRoot(folderPath)
	if !ok {
		return nil
	}
	base := strings.TrimRight(root.Path, "/")
	if folderPath == base {
		return nil
	}
	crumbs := []folderCrumb{{Name: f.rootName(root), Path: base}}
	rest := strings.Split(strings.Trim(strings.TrimPrefix(folderPath, base), "/"), "/")
	at := base
	for _, part := range rest[:len(rest)-1] {
		at += "/" + part
		crumbs = append(crumbs, folderCrumb{Name: part, Path: at})
	}
	return crumbs
}

func folderSortLabel(sort string) string {
	switch sort {
	case backend.SortFolderTitleDesc:
		return "名称（Z-A）"
	case backend.SortFolderCreatedAsc:
		return "最早添加"
	case backend.SortFolderCreatedDesc:
		return "最近添加"
	case backend.SortFolderUpdatedAsc:
		return "最早修改"
	case backend.SortFolderUpdatedDesc:
		return "最近修改"
	default:
		return "名称（A-Z）"
	}
}

package main

import (
	"path/filepath"
	"slices"

	qt "github.com/mappu/miqt/qt6"
)

// askReload shows what changed on disk and asks whether to reload. Tests replace
// it, since a modal dialog cannot open there.
var askReload = (*app).askReloadDialog

// watch follows the tab's file on disk. It watches the directory as well as
// the file, since a save by another program often replaces the file whole.
func (a *app) watch(t *tab) {
	if t.path == "" || a.win == nil {
		return
	}
	if t.watch == nil {
		w := qt.NewQFileSystemWatcher3(a.win.QObject)
		w.OnDirectoryChanged(func(string) { a.fileChanged(t) })
		w.OnFileChanged(func(string) { a.fileChanged(t) })
		t.watch = w
	}
	t.watch.RemovePaths([]string{t.path, filepath.Dir(t.path)})
	if !t.watch.AddPath(filepath.Dir(t.path)) {
		return
	}
	t.watch.AddPaths([]string{t.path})
}

// stopWatch stops following a tab's file.
func (t *tab) stopWatch() {
	if t.watch != nil {
		t.watch.DeleteLater()
		t.watch = nil
	}
}

// fileChanged handles a change to the tab's file on disk: a read-only tab
// follows the file, a tab being edited keeps its text and asks, showing what
// changed.
func (a *app) fileChanged(t *tab) {
	if !slices.Contains(a.tabs, t) {
		return
	}
	text, hash, err := readTextFile(t.path)
	if err != nil || hash == t.hash {
		return
	}
	if !t.loaded {
		return // the next load reads the file anyway
	}
	if t.readOnly && !t.edit.Document().IsModified() {
		a.applyText(t, text, hash)
		return
	}
	if t.external {
		return // already asked about this change
	}
	t.external = true
	if askReload(a, t, text) {
		a.applyText(t, text, hash)
	}
}

// applyText replaces the tab's text with the file's.
func (a *app) applyText(t *tab, text string, hash uint32) {
	t.hash = hash
	t.size = len(text)
	t.mdText = ""
	a.loading = true
	t.edit.SetPlainText(text)
	a.loading = false
	t.edit.Document().SetModifiedWithBool(false)
	t.external = false
	if i := slices.Index(a.tabs, t); i >= 0 {
		a.updateTabLabel(i)
	}
	a.sync()
}

// reload reads the tab's file again, dropping what the tab showed.
func (a *app) reload(t *tab) {
	text, hash, err := readTextFile(t.path)
	if err != nil {
		return
	}
	a.applyText(t, text, hash)
}

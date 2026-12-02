// rot is a lightweight read-only text viewer: tabs of text files, an optional
// per-tab edit mode with explicit save, and a session that restores the last
// open set. The window is Qt 6 through MiQT.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"unsafe"

	qt "github.com/mappu/miqt/qt6"
)

const (
	sessionFile  = "session.json"
	settingsFile = "settings.json"
	recentFile   = "recent-documents.json"
	// notesDir holds untitled notes under the app data directory.
	notesDir = "notes"
)

//go:embed icon.png
var appIcon []byte

// settings are the view preferences kept across runs.
type settings struct {
	Font  string  `json:"font"`
	Theme string  `json:"theme"`
	Size  float32 `json:"size"`
	Wrap  bool    `json:"wrap"`
}

// defaultSettings is the system monospaced font at 16 DIPs.
var defaultSettings = settings{Size: 16, Theme: "Default", Wrap: true}

// fontSizes are the sizes the settings offer, in DIPs.
var fontSizes = []float32{10, 11, 12, 13, 14, 15, 16, 18, 20}

// themeNames are the syntax palettes the settings offer, in the order the
// picker lists them.
var themeNames = []string{
	"Default", "One Dark", "One Light", "GitHub Dark", "GitHub Light",
	"Dracula", "Nord", "Gruvbox Dark", "Tokyo Night", "Solarized Light",
	"Solarized Dark", "Monokai",
}

// tab is one open file. A note has no real path: its text lives in a scratch
// file until saved.
type tab struct {
	edit    *qt.QPlainTextEdit
	page    *qt.QStackedWidget
	md      *qt.QTextBrowser
	close   *qt.QToolButton
	hl      *highlighter
	gutter  *qt.QWidget
	watch   *qt.QFileSystemWatcher
	mdText  string
	path    string
	scratch string
	title   string
	// size is the text's length when loaded, to decide unloading.
	size int
	// hash is the file's content when it was loaded or saved, to notice
	// changes made by other programs.
	hash uint32
	// external says the file changed on disk while the tab had edits.
	external bool
	// loaded says the text is in the editor; an unloaded tab reads its file
	// again when it is chosen.
	loaded bool
	// readOnly is the tab's mode, kept while the tab is unloaded.
	readOnly bool
}

// name is what the tab and the window title call the tab.
func (t *tab) name() string {
	if t.path != "" {
		return filepath.Base(t.path)
	}
	return t.title
}

// unsaved reports whether closing the tab would lose text: it is edited, or
// it is a note holding something.
func (t *tab) unsaved() bool {
	if t.scratch != "" && t.edit.Document().CharacterCount() > 1 {
		return true
	}
	return t.edit.Document().IsModified()
}

// app is the whole application state.
type app struct {
	win      *qt.QMainWindow
	tabsUI   *qt.QTabWidget
	stack    *qt.QStackedWidget
	empty    *qt.QLabel
	status   *qt.QStatusBar
	editItem *qt.QAction
	settings settings
	// pal is the syntax palette every tab draws with, rebuilt when the theme
	// settings or the desktop's light or dark theme change.
	pal palette
	// dataDirOverride, set by tests, redirects the session and settings
	// files to a temp directory.
	dataDirOverride string
	tabs            []*tab
	active          int
	// noteSeq numbers the notes made this run.
	noteSeq int
	// loading is set while a tab's text is replaced programmatically, so
	// the editor's change signal does not mark it dirty.
	loading bool
}

// sessionData is the on-disk session file.
type sessionData struct {
	Tabs   []sessionTab `json:"tabs"`
	Active int          `json:"active"`
}

// sessionTab is one open tab: a file's path, or a note's scratch file and
// title. A plain string is a file, as earlier sessions stored them.
type sessionTab struct {
	Path    string `json:"path,omitempty"`
	Scratch string `json:"scratch,omitempty"`
	Title   string `json:"title,omitempty"`
}

func (s *sessionTab) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, &s.Path)
	}
	type plain sessionTab
	return json.Unmarshal(b, (*plain)(s))
}

// newTab builds a read-only editor tab for the given text.
func (a *app) newTab(path, text string) *tab {
	page := qt.NewQStackedWidget(a.tabsUI.QWidget)
	ed := qt.NewQPlainTextEdit(page.QWidget)
	ed.SetReadOnly(true)
	ed.SetFont(a.editorFont())
	ed.SetLineWrapMode(wrapMode(a.settings.Wrap))
	applyPalette(ed, &a.pal)
	a.loading = true
	ed.SetPlainText(text)
	ed.Document().SetModifiedWithBool(false)
	a.loading = false
	page.AddWidget(ed.QWidget)
	t := &tab{edit: ed, page: page, path: path, size: len(text), loaded: true, readOnly: true}
	t.hl = newHighlighter(ed.Document(), languageFor(path), &a.pal)
	t.gutter = newGutter(ed, &a.pal)
	ed.OnTextChanged(func() { a.textChanged(t) })
	return t
}

// addTab puts the tab at the end of the strip and shows it.
func (a *app) addTab(t *tab) {
	a.tabs = append(a.tabs, t)
	i := len(a.tabs) - 1
	a.tabsUI.AddTab(t.page.QWidget, t.name())
	a.setCloseButton(i, t)
	a.updateTabLabel(i)
	if t.path != "" {
		a.tabsUI.SetTabToolTip(i, t.path)
	}
	a.selectTab(i)
}

// updateTabLabel writes the tab's title, with the dot of unsaved edits.
func (a *app) updateTabLabel(i int) {
	t := a.tabs[i]
	label := t.name()
	if t.unsaved() {
		label = "\u2022 " + label
	}
	a.tabsUI.SetTabText(i, label)
}

// textChanged marks the tab dirty in its label and keeps the title in step.
func (a *app) textChanged(t *tab) {
	if a.loading {
		return
	}
	i := slices.Index(a.tabs, t)
	if i < 0 {
		return
	}
	a.updateTabLabel(i)
	a.sync()
}

// currentChanged follows a click on the tab strip.
func (a *app) currentChanged(i int) {
	if i != a.active {
		a.selectTab(i)
	}
}

// selectTab makes tab i the active one and shows it. The active index is set
// before the strip is switched, so the currentChanged it causes is a no-op.
func (a *app) selectTab(i int) {
	if i < 0 || i >= len(a.tabs) {
		return
	}
	a.active = i
	a.tabsUI.SetCurrentIndex(i)
	a.ensureLoaded(a.tabs[i])
	a.unloadInactive()
	if a.editItem != nil {
		a.editItem.SetChecked(!a.tabs[i].readOnly)
	}
	a.sync()
	a.focusTab(a.tabs[i])
}

// focusTab puts the keyboard where the tab's shown page can take it.
func (a *app) focusTab(t *tab) {
	if t.page.CurrentIndex() == 1 {
		t.md.SetFocus()
		return
	}
	t.edit.SetFocus()
}

// indexOf returns the tab index of path, or -1.
func (a *app) indexOf(path string) int {
	for i, t := range a.tabs {
		if t.path == path {
			return i
		}
	}
	return -1
}

// openPaths opens each valid path as a tab, focusing existing tabs instead of
// duplicating them. It reports the invalid paths for the status bar.
func (a *app) openPaths(paths []string) []string {
	var rejected []string
	for _, p := range paths {
		p = filepath.Clean(p)
		if i := a.indexOf(p); i >= 0 {
			a.selectTab(i)
			continue
		}
		text, hash, err := readTextFile(p)
		if err != nil {
			rejected = append(rejected, p)
			continue
		}
		t := a.newTab(p, text)
		t.hash = hash
		a.addTab(t)
		a.watch(t)
	}
	a.saveSession()
	a.unloadInactive()
	return rejected
}

// ensureLoaded reads the tab's file again after its text was unloaded.
func (a *app) ensureLoaded(t *tab) {
	if t.loaded || t.path == "" {
		return
	}
	text, hash, err := readTextFile(t.path)
	if err != nil {
		return
	}
	t.hash = hash
	t.size = len(text)
	t.loaded = true
	t.mdText = ""
	a.loading = true
	t.edit.SetPlainText(text)
	a.loading = false
	t.edit.Document().SetModifiedWithBool(false)
}

// unload drops an inactive, clean tab's text; the file is read again when the
// tab is chosen, which costs a moment but keeps memory down.
func (a *app) unload(t *tab) {
	if !t.loaded || t.scratch != "" || t.size < unloadBytes || t.edit.Document().IsModified() {
		return
	}
	t.loaded = false
	a.loading = true
	t.edit.SetPlainText("")
	a.loading = false
}

// unloadBytes is how large an inactive tab's text grows before it is dropped.
var unloadBytes = 8 << 20

// unloadInactive drops the text of the inactive tabs worth re-reading.
func (a *app) unloadInactive() {
	for i, t := range a.tabs {
		if i != a.active {
			a.unload(t)
		}
	}
}

// sync shows the editor or the empty state and keeps the title and status
// bar in step with the active tab.
func (a *app) sync() {
	if a.active < len(a.tabs) {
		a.ensureLoaded(a.tabs[a.active])
		a.showTab(a.tabs[a.active])
		a.stack.SetCurrentWidget(a.tabsUI.QWidget)
	} else {
		a.stack.SetCurrentWidget(a.empty.QWidget)
	}
	a.syncTitle()
	a.syncStatus()
}

// showTab picks the page a tab shows: the rendered Markdown of a read-only
// .md file, or its source.
func (a *app) showTab(t *tab) {
	if t.readOnly && isMarkdown(t.path) {
		a.renderMarkdown(t)
		t.page.SetCurrentIndex(1)
		return
	}
	t.page.SetCurrentIndex(0)
}

// syncTitle keeps the window title in step with the active tab: the file
// name, and a (write) suffix in edit mode.
func (a *app) syncTitle() {
	title := "rot"
	if a.active < len(a.tabs) {
		t := a.tabs[a.active]
		title = t.name()
		if !t.readOnly {
			title += " (write)"
		}
	}
	a.win.SetWindowTitle(title)
}

// syncStatus shows the active tab's mode and where it lives.
func (a *app) syncStatus() {
	if a.active >= len(a.tabs) {
		a.status.ShowMessage("")
		return
	}
	t := a.tabs[a.active]
	mode := "read-only"
	if !t.readOnly {
		mode = "edit"
	}
	where := t.path
	if where == "" {
		where = "Not saved yet"
	}
	a.status.ShowMessage(mode + "  \u00b7  " + where)
}

// editorFont returns the configured monospaced font.
func (a *app) editorFont() *qt.QFont {
	f := qt.QFontDatabase_SystemFont(qt.QFontDatabase__FixedFont)
	if a.settings.Font != "" {
		f.SetFamily(a.settings.Font)
	}
	f.SetPointSizeF(float64(a.settings.Size))
	return f
}

// refreshPalette picks the syntax palette, following the desktop's light or
// dark theme for the default one.
func (a *app) refreshPalette() {
	window := a.win.Palette().Color(qt.QPalette__Active, qt.QPalette__Window)
	a.pal = paletteFor(a.settings.Theme, window.Lightness() < 128)
}

// applyTheme re-colors every open tab after the theme settings changed.
func (a *app) applyTheme() {
	a.refreshPalette()
	for _, t := range a.tabs {
		applyPalette(t.edit, &a.pal)
		t.hl.setPalette(&a.pal)
		t.gutter.Update()
		a.styleMarkdown(t)
	}
}

// applyPalette colors an editor's background, text and selection.
func applyPalette(ed *qt.QPlainTextEdit, p *palette) {
	qp := ed.Palette()
	qp.SetColor2(qt.QPalette__Base, qt.NewQColor6(p.background))
	qp.SetColor2(qt.QPalette__Text, qt.NewQColor6(p.text))
	qp.SetColor2(qt.QPalette__Highlight, qt.NewQColor6(p.selection))
	qp.SetColor2(qt.QPalette__HighlightedText, qt.NewQColor6(p.text))
	ed.SetPalette(qp)
	// The viewport paints itself from its own palette, which does not follow
	// the editor's, and a palette change repaints only what Qt marks dirty:
	// the stale background stays until the whole viewport is asked again.
	ed.Viewport().SetPalette(qp)
	ed.Viewport().Update()
}

// applyStyle pushes the font and wrap settings to every open tab.
func (a *app) applyStyle() {
	font := a.editorFont()
	mode := wrapMode(a.settings.Wrap)
	for _, t := range a.tabs {
		t.edit.SetFont(font)
		t.edit.SetLineWrapMode(mode)
		t.gutter.SetFont(font)
		t.gutter.Update()
		a.styleMarkdown(t)
	}
}

// newNote opens an empty untitled note, editable at once, whose text lives in
// a scratch file until it is saved somewhere.
func (a *app) newNote() {
	name := fmt.Sprintf("note-%d.txt", time.Now().UnixNano())
	scratch, err := a.dataPath(filepath.Join(notesDir, name))
	if err != nil {
		log.Printf("create note: %v", err)
		return
	}
	a.noteSeq++
	t := a.newTab("", "")
	t.scratch = scratch
	t.title = fmt.Sprintf("Untitled %d", a.noteSeq)
	t.readOnly = false
	t.edit.SetReadOnly(false)
	a.addTab(t)
	a.saveSession()
}

// writeNote saves a note's text to its scratch file.
func (a *app) writeNote(t *tab) error {
	if err := os.MkdirAll(filepath.Dir(t.scratch), 0o755); err != nil {
		return err
	}
	return writeFileAtomic(t.scratch, []byte(t.edit.ToPlainText()))
}

// closeTab removes tab i and selects a neighboring tab.
func (a *app) closeTab(i int) {
	t := a.tabs[i]
	t.stopWatch()
	if t.scratch != "" {
		_ = os.Remove(t.scratch)
	}
	a.tabs = append(a.tabs[:i], a.tabs[i+1:]...)
	a.tabsUI.RemoveTab(i)
	a.active = max(a.tabsUI.CurrentIndex(), 0)
	a.saveSession()
	a.unloadInactive()
	a.sync()
}

// requestClose closes tab i, asking about unsaved edits first.
func (a *app) requestClose(i int) {
	t := a.tabs[i]
	if t.unsaved() {
		switch a.confirmDirty(t) {
		case 0:
			if t.scratch != "" {
				a.saveNote(t, func() { a.closeTab(i) })
				return
			}
			if err := a.saveTab(t); err != nil {
				if !errors.Is(err, errSaveCanceled) {
					errorDialog(a.win, "Save failed", err.Error())
				}
				return
			}
		case 1: // discard
		default:
			return
		}
	}
	a.closeTab(i)
}

// closeActiveTab is the menu action for Close Tab.
func (a *app) closeActiveTab() {
	if a.active < len(a.tabs) {
		a.requestClose(a.active)
	}
}

// saveActiveTab is the menu action for Save: a note asks where to go.
func (a *app) saveActiveTab() {
	if a.active >= len(a.tabs) {
		return
	}
	t := a.tabs[a.active]
	if t.scratch != "" {
		a.saveNote(t, nil)
		return
	}
	if err := a.saveTab(t); err != nil && !errors.Is(err, errSaveCanceled) {
		errorDialog(a.win, "Save failed", err.Error())
	}
}

// errSaveCanceled reports a save the user called off after the file was found
// changed on disk.
var errSaveCanceled = errors.New("save canceled")

// changedOnDisk reports whether the file's content differs from what the tab
// loaded or last saved.
func changedOnDisk(t *tab) bool {
	data, err := os.ReadFile(t.path)
	if err != nil {
		return false
	}
	return hashBytes(data) != t.hash
}

// saveTab writes the tab's text to its file and clears the dirty state. A
// file another program changed is not overwritten without asking.
func (a *app) saveTab(t *tab) error {
	if changedOnDisk(t) {
		if a.ask("File changed on disk",
			filepath.Base(t.path)+" changed since it was opened. Saving now replaces those changes.",
			"Overwrite", "Cancel") != 0 {
			return errSaveCanceled
		}
	}
	blob := savedBytes(t.edit.ToPlainText())
	if err := writeFileAtomic(t.path, blob); err != nil {
		return err
	}
	t.hash = hashBytes(blob)
	t.size = len(blob)
	t.external = false
	t.edit.Document().SetModifiedWithBool(false)
	if i := slices.Index(a.tabs, t); i >= 0 {
		a.updateTabLabel(i)
	}
	a.watch(t)
	a.sync()
	return nil
}

// saveNote asks where note t goes, writes it there, drops its scratch file,
// and makes it a file tab. done runs after a successful save.
func (a *app) saveNote(t *tab, done func()) {
	path := qt.QFileDialog_GetSaveFileName4(a.win.QWidget, "Save note", t.title+".txt", "")
	if path == "" {
		return
	}
	blob := savedBytes(t.edit.ToPlainText())
	if err := writeFileAtomic(path, blob); err != nil {
		errorDialog(a.win, "Save failed", err.Error())
		return
	}
	t.hash = hashBytes(blob)
	t.size = len(blob)
	_ = os.Remove(t.scratch)
	t.scratch = ""
	t.path = path
	t.mdText = ""
	t.hl.setLanguage(languageFor(path))
	a.watch(t)
	t.edit.Document().SetModifiedWithBool(false)
	if i := a.indexOf(path); i >= 0 {
		a.updateTabLabel(i)
	}
	a.saveSession()
	a.sync()
	if done != nil {
		done()
	}
}

// setEditMode flips the active tab between read-only and edit mode.
func (a *app) setEditMode(on bool) {
	if a.active >= len(a.tabs) {
		a.editItem.SetChecked(false)
		return
	}
	t := a.tabs[a.active]
	a.ensureLoaded(t)
	t.readOnly = !on
	t.edit.SetReadOnly(t.readOnly)
	a.sync()
	a.focusTab(t)
}

// switchTab moves the active index by delta and wraps around.
func (a *app) switchTab(delta int) {
	n := len(a.tabs)
	if n == 0 {
		return
	}
	a.selectTab(((a.active+delta)%n + n) % n)
	a.saveSession()
}

// dataPath returns the path of a file under the app data directory, or under
// the test override.
func (a *app) dataPath(name string) (string, error) {
	if a.dataDirOverride != "" {
		return filepath.Join(a.dataDirOverride, name), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "rot")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

// saveSession writes the session file atomically.
func (a *app) saveSession() {
	path, err := a.dataPath(sessionFile)
	if err != nil {
		return
	}
	data := sessionData{Active: a.active}
	for _, t := range a.tabs {
		if t.scratch != "" {
			if err := a.writeNote(t); err != nil {
				log.Printf("save note %s: %v", t.title, err)
			}
			data.Tabs = append(data.Tabs, sessionTab{Scratch: t.scratch, Title: t.title})
			continue
		}
		data.Tabs = append(data.Tabs, sessionTab{Path: t.path})
	}
	blob, err := json.Marshal(data)
	if err != nil {
		return
	}
	_ = writeFileAtomic(path, blob)
}

// saveSettings writes the settings file atomically.
func (a *app) saveSettings() {
	path, err := a.dataPath(settingsFile)
	if err != nil {
		return
	}
	blob, err := json.Marshal(a.settings)
	if err != nil {
		return
	}
	_ = writeFileAtomic(path, blob)
}

// loadSettings reads the settings file, keeping the defaults for anything
// missing or unreadable.
func (a *app) loadSettings() {
	a.settings = defaultSettings
	path, err := a.dataPath(settingsFile)
	if err != nil {
		return
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var s struct {
		Font  string  `json:"font"`
		Theme string  `json:"theme"`
		Size  float32 `json:"size"`
		Wrap  *bool   `json:"wrap"`
	}
	if err := json.Unmarshal(blob, &s); err != nil {
		return
	}
	if s.Size > 0 {
		a.settings.Size = s.Size
	}
	if s.Theme != "" {
		a.settings.Theme = s.Theme
	}
	if s.Wrap != nil {
		a.settings.Wrap = *s.Wrap
	}
	a.settings.Font = s.Font
}

// loadSession reads the session file, dropping missing or invalid paths. It
// rewrites the file when any entry was pruned.
func (a *app) loadSession() {
	path, err := a.dataPath(sessionFile)
	if err != nil {
		return
	}
	blob, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var data sessionData
	if err := json.Unmarshal(blob, &data); err != nil {
		return
	}
	pruned := false
	for _, st := range data.Tabs {
		ok := a.loadNote(st)
		if st.Scratch == "" {
			ok = a.loadFileTab(st)
		}
		if !ok {
			pruned = true
		}
	}
	a.active = data.Active
	if a.active >= len(a.tabs) || a.active < 0 {
		a.active = 0
	}
	if len(a.tabs) > 0 {
		a.tabsUI.SetCurrentIndex(a.active)
	}
	if pruned || len(a.tabs) > 0 {
		a.saveSession()
	}
}

// loadNote restores an untitled note; false when its scratch file is gone.
func (a *app) loadNote(st sessionTab) bool {
	if st.Scratch == "" {
		return false
	}
	text, _, err := readTextFile(st.Scratch)
	if err != nil {
		return false
	}
	t := a.newTab("", text)
	t.scratch = st.Scratch
	t.title = st.Title
	if t.title == "" {
		t.title = "Untitled"
	}
	t.readOnly = false
	t.edit.SetReadOnly(false)
	a.noteSeq++
	a.addTab(t)
	return true
}

// loadFileTab restores a file tab; false when the file is gone or is no
// longer text.
func (a *app) loadFileTab(st sessionTab) bool {
	if _, err := os.Stat(st.Path); err != nil {
		return false
	}
	text, hash, err := readTextFile(st.Path)
	if err != nil {
		return false
	}
	t := a.newTab(st.Path, text)
	t.hash = hash
	a.addTab(t)
	a.watch(t)
	return true
}

// showRejected reports the paths that failed validation.
func (a *app) showRejected(paths []string) {
	for _, p := range paths {
		a.status.ShowMessage(p + " is not UTF-8 text")
		notify("Cannot open file", p+" is not UTF-8 text")
	}
}

// openDialog runs the Open dialog and opens what it returns.
func (a *app) openDialog() {
	paths := qt.QFileDialog_GetOpenFileNames4(a.win.QWidget, "Open files", "", "All files (*)")
	if len(paths) == 0 {
		return
	}
	a.showRejected(a.openPaths(paths))
	a.addRecent(paths)
	a.sync()
}

// confirmDirty asks Save / Discard / Cancel for a tab with unsaved edits. It
// returns 0 save, 1 discard, 2 cancel.
func (a *app) confirmDirty(t *tab) int {
	i := a.ask("Unsaved changes", t.name()+" has unsaved changes.", "Save", "Discard", "Cancel")
	if i < 0 {
		return 2
	}
	return i
}

// argPaths returns the regular files among args: relative ones resolved
// against wd, flags skipped, and file:// URLs decoded.
func argPaths(args []string, wd string) []string {
	var paths []string
	for _, a := range args {
		if a == "" || strings.HasPrefix(a, "-") {
			continue
		}
		p := a
		if u, err := url.Parse(a); err == nil && u.Scheme == "file" {
			p = u.Path
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(wd, p)
		}
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() {
			paths = append(paths, p)
		}
	}
	return paths
}

// crcTable is the checksum of file contents: hardware accelerated and plenty
// for telling whether another program changed a file.
var crcTable = crc32.MakeTable(crc32.Castagnoli)

func hashBytes(b []byte) uint32 { return crc32.Checksum(b, crcTable) }

// readTextFile reads path, accepting only UTF-8 text without NUL bytes, and
// returns its content and checksum.
func readTextFile(path string) (string, uint32, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", 0, err
	}
	if !utf8.Valid(data) {
		return "", 0, fmt.Errorf("%s is not valid UTF-8", path)
	}
	if slices.Contains(data, 0) {
		return "", 0, fmt.Errorf("%s is not text (contains NUL bytes)", path)
	}
	// The editor copies the text into its document, so this string only has
	// to live until then: sharing the read bytes avoids a second full copy
	// of a large file, which would double the peak at open.
	return unsafe.String(unsafe.SliceData(data), len(data)), hashBytes(data), nil
}

// isMarkdown reports whether path names a file rot shows as Markdown.
func isMarkdown(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown":
		return true
	}
	return false
}

// savedBytes is the text as it goes to disk: a final newline is added when it
// is missing, so rot never writes a file whose last line has no ending.
func savedBytes(text string) []byte {
	if text == "" || strings.HasSuffix(text, "\n") {
		return []byte(text)
	}
	return []byte(text + "\n")
}

// writeFileAtomic writes blob to path through a temp file and a rename, so a
// partial write never replaces a valid file. An existing file keeps its
// permissions.
func writeFileAtomic(path string, blob []byte) error {
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, blob, mode); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func main() {
	qt.NewQApplication(os.Args)
	qt.QCoreApplication_SetApplicationName("rot")
	startDir, err := os.Getwd()
	if err != nil {
		startDir = "."
	}
	paths := argPaths(os.Args[1:], startDir)
	// A running rot takes the files and this launch ends, as one app per
	// session.
	if connectInstance(paths) {
		return
	}
	a := &app{}
	a.loadSettings()
	a.initWindow()
	a.listenInstance()
	a.loadSession()
	a.showRejected(a.openPaths(paths))
	a.sync()
	a.win.Show()
	qt.QApplication_Exec()
}

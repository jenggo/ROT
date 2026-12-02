package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	qt "github.com/mappu/miqt/qt6"
)

// TestMain starts one Qt application for the whole package: widgets need it,
// and the offscreen platform keeps the tests headless.
func TestMain(m *testing.M) {
	os.Setenv("QT_QPA_PLATFORM", "offscreen")
	qt.NewQApplication([]string{"rot-test"})
	os.Exit(m.Run())
}

// newApp returns an app whose window is built but never shown.
func newApp(t *testing.T, dir string) *app {
	t.Helper()
	a := &app{dataDirOverride: dir}
	a.loadSettings()
	a.initWindow()
	return a
}

func newTestApp(t *testing.T) *app {
	t.Helper()
	return newApp(t, t.TempDir())
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadTextFile(t *testing.T) {
	valid := writeFile(t, "ok.txt", "hello world\n")
	if _, _, err := readTextFile(valid); err != nil {
		t.Fatalf("valid UTF-8 rejected: %v", err)
	}

	bad := writeFile(t, "bad.txt", string([]byte{'h', 0xff, 0xfe}))
	if _, _, err := readTextFile(bad); err == nil {
		t.Fatal("invalid UTF-8 accepted")
	}

	nul := writeFile(t, "nul.bin", "a\x00b")
	if _, _, err := readTextFile(nul); err == nil {
		t.Fatal("NUL bytes accepted")
	}
}

func TestOpenPathsDedup(t *testing.T) {
	a := newTestApp(t)
	p1 := writeFile(t, "one.txt", "one")
	p2 := writeFile(t, "two.txt", "two")

	rejected := a.openPaths([]string{p1, p2})
	if len(rejected) != 0 || len(a.tabs) != 2 {
		t.Fatalf("open: rejected=%v tabs=%d", rejected, len(a.tabs))
	}

	a.openPaths([]string{p1})
	if len(a.tabs) != 2 {
		t.Fatalf("duplicate added: tabs=%d", len(a.tabs))
	}
	if a.active != 0 {
		t.Fatalf("existing tab not focused: active=%d", a.active)
	}
}

func TestCloseTabSelectsNeighbor(t *testing.T) {
	a := newTestApp(t)
	paths := []string{
		writeFile(t, "a.txt", "a"),
		writeFile(t, "b.txt", "b"),
		writeFile(t, "c.txt", "c"),
	}
	a.openPaths(paths)
	if a.active != 2 {
		t.Fatalf("active=%d, want last", a.active)
	}
	a.closeTab(2)
	if a.active != 1 || len(a.tabs) != 2 {
		t.Fatalf("after closing last: active=%d tabs=%d", a.active, len(a.tabs))
	}
	a.closeTab(0)
	if a.active != 0 || len(a.tabs) != 1 {
		t.Fatalf("after closing first: active=%d tabs=%d", a.active, len(a.tabs))
	}
	a.closeTab(0)
	if len(a.tabs) != 0 || a.active != 0 {
		t.Fatalf("after closing only tab: tabs=%d active=%d", len(a.tabs), a.active)
	}
}

func TestSaveTabWritesAndClearsDirty(t *testing.T) {
	path := writeFile(t, "s.txt", "before")
	a := newTestApp(t)
	a.openPaths([]string{path})
	tb := a.tabs[0]
	tb.edit.SelectAll()
	tb.edit.InsertPlainText("after ")
	if !tb.edit.Document().IsModified() {
		t.Fatal("document not dirty after edit")
	}
	if err := a.saveTab(tb); err != nil {
		t.Fatal(err)
	}
	if tb.edit.Document().IsModified() {
		t.Fatal("still dirty after save")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), "after ") {
		t.Fatalf("file not saved: %q", got)
	}
}

func TestSessionPruneAndRestore(t *testing.T) {
	dir := t.TempDir()
	p1 := writeFile(t, "keep.txt", "keep")
	missing := filepath.Join(dir, "gone.txt")
	p3 := writeFile(t, "bad.txt", string([]byte{0xff}))

	sess, err := json.Marshal(sessionData{Tabs: []sessionTab{{Path: p1}, {Path: missing}, {Path: p3}}, Active: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, sessionFile), sess, 0o644); err != nil {
		t.Fatal(err)
	}
	a := newApp(t, dir)
	a.loadSession()

	if len(a.tabs) != 1 || a.tabs[0].path != p1 {
		t.Fatalf("tabs=%v", a.tabs)
	}
	if a.active != 0 {
		t.Fatalf("active=%d", a.active)
	}
	// The session file must be rewritten without the stale entries.
	blob, err := os.ReadFile(filepath.Join(dir, sessionFile))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(blob), missing) {
		t.Fatalf("session still lists missing path: %s", blob)
	}
}

func TestSaveTabKeepsModeAndHash(t *testing.T) {
	path := writeFile(t, "s.txt", "before")
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	a.openPaths([]string{path})
	tb := a.tabs[0]
	tb.edit.SelectAll()
	tb.edit.InsertPlainText("after ")
	if err := a.saveTab(tb); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode=%v, want 0600", info.Mode().Perm())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if tb.hash != hashBytes(data) {
		t.Fatal("hash not updated after save")
	}
	// A temp file must not be left behind.
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}
}

func TestSaveAddsFinalNewline(t *testing.T) {
	path := writeFile(t, "n.txt", "one")
	a := newTestApp(t)
	a.openPaths([]string{path})
	tb := a.tabs[0]
	tb.edit.SelectAll()
	tb.edit.InsertPlainText("two")
	if err := a.saveTab(tb); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "two\n" {
		t.Fatalf("saved %q, want %q", got, "two\n")
	}
	if tb.hash != hashBytes(got) {
		t.Fatal("hash does not match the written file")
	}
	if changedOnDisk(tb) {
		t.Fatal("tab reports a change right after saving")
	}
}

func TestChangedOnDisk(t *testing.T) {
	path := writeFile(t, "c.txt", "one")
	a := newTestApp(t)
	a.openPaths([]string{path})
	tb := a.tabs[0]
	if changedOnDisk(tb) {
		t.Fatal("fresh tab reported changed")
	}
	if err := os.WriteFile(path, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !changedOnDisk(tb) {
		t.Fatal("edited file not reported changed")
	}
}

func TestSessionAtomicWrite(t *testing.T) {
	dir := t.TempDir()
	a := newApp(t, dir)
	p := writeFile(t, "x.txt", "x")
	a.openPaths([]string{p})

	tmp := filepath.Join(dir, sessionFile+".tmp")
	if _, err := os.Stat(tmp); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}
	blob, err := os.ReadFile(filepath.Join(dir, sessionFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(blob), p) {
		t.Fatalf("session missing tab: %s", blob)
	}
}

func TestTabBarView(t *testing.T) {
	a := newTestApp(t)
	a.openPaths([]string{
		writeFile(t, "a.go", "package main"),
		writeFile(t, "b.txt", "plain"),
	})
	// The strip must hold one tab per open file.
	if got := a.tabsUI.Count(); got != 2 {
		t.Fatalf("tabs in strip=%d, want 2", got)
	}
	if got := a.tabsUI.TabText(0); got != "a.go" {
		t.Fatalf("tab 0 text=%q", got)
	}
	if got := a.tabsUI.TabText(1); got != "b.txt" {
		t.Fatalf("tab 1 text=%q", got)
	}

	// A dirty tab shows the marker.
	a.tabs[1].edit.InsertPlainText("edit ")
	if got := a.tabsUI.TabText(1); !strings.HasPrefix(got, "\u2022 ") {
		t.Fatalf("dirty marker missing: %q", got)
	}

	// Ctrl+PageDown cycles tabs; closing goes through the dirty confirm,
	// so mark the tab saved first and close through requestClose.
	a.switchTab(1)
	if a.active != 0 {
		t.Fatalf("switchTab did not wrap to tab 0: active=%d", a.active)
	}
	a.tabs[1].edit.Document().SetModifiedWithBool(false)
	a.requestClose(1)
	a.requestClose(0)
	if len(a.tabs) != 0 {
		t.Fatalf("tabs left open: %d", len(a.tabs))
	}
	if got := a.stack.CurrentIndex(); got != 1 {
		t.Fatalf("empty state not shown after closing all tabs: page=%d", got)
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	a := newApp(t, dir)
	if a.settings != defaultSettings {
		t.Fatalf("defaults: %+v", a.settings)
	}

	a.settings = settings{Font: "Fira Code", Size: 16, Theme: "Monokai", Wrap: true}
	a.saveSettings()

	b := newApp(t, dir)
	if b.settings != a.settings {
		t.Fatalf("loaded %+v, want %+v", b.settings, a.settings)
	}
}

func TestSettingsKeepWrapDefault(t *testing.T) {
	dir := t.TempDir()
	// A settings file from before wrap existed keeps the wrapped default.
	old := []byte(`{"font":"Fira Code","size":14,"theme":"Nord"}`)
	if err := os.WriteFile(filepath.Join(dir, settingsFile), old, 0o644); err != nil {
		t.Fatal(err)
	}
	a := newApp(t, dir)
	if !a.settings.Wrap {
		t.Fatal("wrap default lost")
	}
	if a.settings.Size != 14 {
		t.Fatalf("size=%v", a.settings.Size)
	}

	// Turning it off persists.
	a.settings.Wrap = false
	a.saveSettings()
	b := newApp(t, dir)
	if b.settings.Wrap {
		t.Fatal("wrap on after saving it off")
	}
}

func TestApplyThemeRecolorsTabs(t *testing.T) {
	a := newTestApp(t)
	a.openPaths([]string{writeFile(t, "t.go", "package main")})
	a.settings.Theme = "Monokai"
	a.applyTheme()
	want := palettes["Monokai"]
	if a.pal.background != want.background || a.pal.text != want.text {
		t.Fatalf("palette=%+v, want the Monokai one", a.pal)
	}
	got := a.tabs[0].edit.Palette().Color(qt.QPalette__Active, qt.QPalette__Base)
	if got.Name() != want.background {
		t.Fatalf("editor background=%q, want %q", got.Name(), want.background)
	}
	got = a.tabs[0].edit.Viewport().Palette().Color(qt.QPalette__Active, qt.QPalette__Text)
	if got.Name() != want.text {
		t.Fatalf("viewport text color=%q, want %q", got.Name(), want.text)
	}
}

func TestMarkdownFollowsSettings(t *testing.T) {
	a := newTestApp(t)
	a.openPaths([]string{writeFile(t, "n.md", "# Title\n\nbody\n")})
	page := a.tabs[0].md
	if page == nil {
		t.Fatal("no rendered page")
	}

	a.settings.Theme = "Dracula"
	a.settings.Size = 20
	a.applyTheme()
	a.applyStyle()
	want := palettes["Dracula"]
	if !strings.Contains(page.StyleSheet(), want.background) || !strings.Contains(page.StyleSheet(), want.text) {
		t.Fatalf("page stylesheet does not carry the palette: %q", page.StyleSheet())
	}
	if got := page.Document().DefaultFont().PointSizeF(); got != 20 {
		t.Fatalf("page font size=%v, want 20", got)
	}
	if txt := page.ToPlainText(); txt == "" {
		t.Fatal("page lost its text after restyling")
	}
}

func TestSettingsDialogBuilds(t *testing.T) {
	a := newTestApp(t)
	// Values a hand-edited settings file can hold: a family and a theme that
	// are not installed, and a size that is not offered.
	a.settings = settings{Font: "No Such Family", Size: 17, Theme: "No Such Theme"}
	dlg := a.buildSettingsDialog()
	dlg.Reject()
}

func TestWheelSwitchesTabs(t *testing.T) {
	a := newTestApp(t)
	a.openPaths([]string{
		writeFile(t, "a.txt", "a"),
		writeFile(t, "b.txt", "b"),
		writeFile(t, "c.txt", "c"),
	})
	// The last opened tab is the active one: 2 of 3.
	if a.active != 2 {
		t.Fatalf("active=%d, want 2", a.active)
	}
	roll := func(dy int) {
		pos := qt.NewQPointF3(10, 10)
		ev := qt.NewQWheelEvent(pos, pos, *qt.NewQPoint(), *qt.NewQPoint2(0, dy), qt.NoButton, qt.NoModifier, qt.ScrollUpdate, false)
		qt.QCoreApplication_SendEvent(a.tabsUI.TabBar().QObject, ev.QEvent)
	}
	roll(-120)
	if a.active != 0 {
		t.Fatalf("wheel down: active=%d, want 0 (wraps)", a.active)
	}
	roll(120)
	if a.active != 2 {
		t.Fatalf("wheel up: active=%d, want 2 (wraps)", a.active)
	}
}

func TestNotesPersist(t *testing.T) {
	dir := t.TempDir()
	a := newApp(t, dir)
	a.newNote()
	if a.tabs[0].scratch == "" {
		t.Fatal("note has no scratch file")
	}
	if a.tabs[0].readOnly {
		t.Fatal("new note is read-only")
	}
	a.tabs[0].edit.InsertPlainText("remember this")
	a.saveSession()

	b := newApp(t, dir)
	b.loadSession()
	if len(b.tabs) != 1 {
		t.Fatalf("tabs=%d", len(b.tabs))
	}
	if got := b.tabs[0].edit.ToPlainText(); got != "remember this" {
		t.Fatalf("note text %q", got)
	}
	if b.tabs[0].title != "Untitled 1" {
		t.Fatalf("title %q", b.tabs[0].title)
	}
	if !b.tabs[0].unsaved() {
		t.Fatal("restored note with text reported saved")
	}
}

func TestNoteWithTextIsUnsaved(t *testing.T) {
	a := newTestApp(t)
	a.newNote()
	if a.tabs[0].unsaved() {
		t.Fatal("empty note reported unsaved")
	}
	a.tabs[0].edit.InsertPlainText("hi")
	if !a.tabs[0].unsaved() {
		t.Fatal("note with text reported saved")
	}
	a.tabs[0].edit.Document().SetModifiedWithBool(false)
	if !a.tabs[0].unsaved() {
		t.Fatal("note with text reported saved after a mark-saved")
	}
}

func TestCloseNoteRemovesScratch(t *testing.T) {
	a := newTestApp(t)
	a.newNote()
	scratch := a.tabs[0].scratch
	a.closeTab(0)
	if _, err := os.Stat(scratch); !os.IsNotExist(err) {
		t.Fatal("scratch file left behind")
	}
}

func TestSessionStringTabsMigrate(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, "old.txt", "old")
	if err := os.WriteFile(filepath.Join(dir, sessionFile), []byte(`{"tabs":["`+p+`"],"active":0}`), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newApp(t, dir)
	a.loadSession()
	if len(a.tabs) != 1 || a.tabs[0].path != p {
		t.Fatalf("tabs=%v", a.tabs)
	}
}

func TestArgPaths(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "dump.sql")
	if err := os.WriteFile(p, []byte("select 1"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := argPaths([]string{"--flag", "dump.sql", "missing.txt", "file://" + p}, dir)
	if len(got) != 2 || got[0] != p || got[1] != p {
		t.Fatalf("paths=%v, want %q twice", got, p)
	}
}

func TestArrowKeysSwitchTabs(t *testing.T) {
	a := newTestApp(t)
	a.openPaths([]string{
		writeFile(t, "a.txt", "a"),
		writeFile(t, "b.txt", "b"),
		writeFile(t, "c.txt", "c"),
	})
	// A shortcut matches only in an active window with a focused widget.
	a.win.Show()
	qt.QCoreApplication_ProcessEvents()
	qt.QApplication_SetActiveWindow(a.win.QWidget)
	a.tabs[0].edit.SetFocus()
	qt.QCoreApplication_ProcessEvents()

	press := func(key, want int) {
		ev := qt.NewQKeyEvent(qt.QEvent__KeyPress, key, qt.ControlModifier)
		qt.QCoreApplication_SendEvent(a.tabs[0].edit.QObject, ev.QEvent)
		if a.active != want {
			t.Fatalf("after key %d: active=%d, want %d", key, a.active, want)
		}
	}
	// The last opened tab is active; both key pairs wrap around.
	press(int(qt.Key_Right), 0)
	press(int(qt.Key_Left), 2)
	press(int(qt.Key_PageDown), 0)
	press(int(qt.Key_PageUp), 2)
}

func TestUnloadInactiveTabs(t *testing.T) {
	old := unloadBytes
	unloadBytes = 4
	defer func() { unloadBytes = old }()

	a := newTestApp(t)
	a.openPaths([]string{
		writeFile(t, "a.txt", "aaaa"),
		writeFile(t, "b.txt", "bbbb"),
	})
	if a.tabs[0].loaded {
		t.Fatal("inactive large tab not unloaded")
	}
	if !a.tabs[1].loaded {
		t.Fatal("active tab unloaded")
	}

	a.switchTab(-1)
	if !a.tabs[0].loaded {
		t.Fatal("tab not loaded when chosen")
	}
	if got := a.tabs[0].edit.ToPlainText(); got != "aaaa" {
		t.Fatalf("reloaded text %q", got)
	}
	if a.tabs[1].loaded {
		t.Fatal("previously active tab not unloaded")
	}
}

func TestUnsavedTabNotUnloaded(t *testing.T) {
	old := unloadBytes
	unloadBytes = 4
	defer func() { unloadBytes = old }()

	a := newTestApp(t)
	a.openPaths([]string{
		writeFile(t, "a.txt", "aaaa"),
		writeFile(t, "b.txt", "bbbb"),
	})
	a.switchTab(-1) // loads tab 0
	a.tabs[0].edit.InsertPlainText("edited ")
	a.switchTab(1)
	if !a.tabs[0].loaded {
		t.Fatal("tab with unsaved edits unloaded")
	}
}

func TestIsMarkdown(t *testing.T) {
	for _, path := range []string{"README.md", "guide.markdown", "notes.MDOWN"} {
		if !isMarkdown(path) {
			t.Errorf("%s not recognized as Markdown", path)
		}
	}
	for _, path := range []string{"main.go", "notes.txt", "md"} {
		if isMarkdown(path) {
			t.Errorf("%s recognized as Markdown", path)
		}
	}
}

func TestMarkdownRendersOnlyInReadOnly(t *testing.T) {
	a := newTestApp(t)
	a.openPaths([]string{writeFile(t, "doc.md", "# Rendered heading\n\nBody text.\n")})
	tb := a.tabs[0]
	if got := tb.page.CurrentIndex(); got != 1 {
		t.Fatalf("read-only page = %d, want the rendered Markdown", got)
	}
	if got := tb.md.ToPlainText(); !strings.Contains(got, "Rendered heading") || !strings.Contains(got, "Body text.") {
		t.Fatalf("not rendered: %q", got)
	}

	a.setEditMode(true)
	if got := tb.page.CurrentIndex(); got != 0 {
		t.Fatalf("edit page = %d, want the source", got)
	}
	a.setEditMode(false)
	if got := tb.page.CurrentIndex(); got != 1 {
		t.Fatalf("back to read-only page = %d", got)
	}
}

func TestPlainFileKeepsSourcePage(t *testing.T) {
	a := newTestApp(t)
	a.openPaths([]string{writeFile(t, "note.txt", "plain")})
	if got := a.tabs[0].page.CurrentIndex(); got != 0 {
		t.Fatalf("page = %d, want the source", got)
	}
	if a.tabs[0].md != nil {
		t.Fatal("browser built for a plain file")
	}
}

func TestCloseButtonClosesTab(t *testing.T) {
	a := newTestApp(t)
	a.openPaths([]string{writeFile(t, "a.txt", "a"), writeFile(t, "b.txt", "b")})
	btn := a.tabs[0].close
	if btn == nil {
		t.Fatal("tab has no close button")
	}
	pos := qt.NewQPointF3(float64(btn.Width()/2), float64(btn.Height()/2))
	for _, typ := range []qt.QEvent__Type{qt.QEvent__MouseButtonPress, qt.QEvent__MouseButtonRelease} {
		ev := qt.NewQMouseEvent(typ, pos, qt.LeftButton, qt.LeftButton, qt.NoModifier)
		qt.QCoreApplication_SendEvent(btn.QObject, ev.QEvent)
	}
	if len(a.tabs) != 1 {
		t.Fatalf("close button did not close the tab: tabs=%d", len(a.tabs))
	}
}

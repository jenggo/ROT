package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestFileChangedReloads(t *testing.T) {
	a := newTestApp(t)
	path := writeFile(t, "w.txt", "one")
	a.openPaths([]string{path})
	tb := a.tabs[0]
	if tb.watch == nil {
		t.Fatal("file is not watched")
	}
	if err := os.WriteFile(path, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.fileChanged(tb)
	if got := tb.edit.ToPlainText(); got != "two" {
		t.Fatalf("reloaded %q, want the file's new text", got)
	}
	if tb.external {
		t.Fatal("clean tab reported an external change")
	}
}

func TestFileChangedKeepsEdits(t *testing.T) {
	stubAskReload(t, false)
	a := newTestApp(t)
	path := writeFile(t, "w.txt", "one")
	a.openPaths([]string{path})
	tb := a.tabs[0]
	tb.edit.InsertPlainText("x")
	if err := os.WriteFile(path, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.fileChanged(tb)
	if !tb.external {
		t.Fatal("edited tab did not note the external change")
	}
	if got := tb.edit.ToPlainText(); got == "two" {
		t.Fatal("edits were dropped by the change")
	}

	a.reload(tb)
	if tb.external {
		t.Fatal("reload left the tab marked external")
	}
	if got := tb.edit.ToPlainText(); got != "two" {
		t.Fatalf("reloaded %q", got)
	}
}

// stubAskReload answers the reload dialog for a test.
func stubAskReload(t *testing.T, reload bool) {
	t.Helper()
	restore := askReload
	askReload = func(*app, *tab, string) bool { return reload }
	t.Cleanup(func() { askReload = restore })
}

func TestAddRecent(t *testing.T) {
	dir := t.TempDir()
	a := newApp(t, dir)
	a.addRecent([]string{"/a", "/b"})
	a.addRecent([]string{"/a"})

	blob, err := os.ReadFile(filepath.Join(dir, recentFile))
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	if err := json.Unmarshal(blob, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0] != "/a" || list[1] != "/b" {
		t.Fatalf("recent = %v, want [/a /b]", list)
	}

	for i := range 20 {
		a.addRecent([]string{string(rune('a' + i))})
	}
	blob, err = os.ReadFile(filepath.Join(dir, recentFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(blob, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != maxRecent {
		t.Fatalf("kept %d documents, want %d", len(list), maxRecent)
	}
}

func TestConnectInstanceWithoutServer(t *testing.T) {
	if connectInstance([]string{"/tmp/x"}) {
		t.Fatal("connected without a listening instance")
	}
}

func TestFileChangedAsksInEditMode(t *testing.T) {
	stubAskReload(t, false)
	a := newTestApp(t)
	path := writeFile(t, "w.txt", "one")
	a.openPaths([]string{path})
	tb := a.tabs[0]
	a.setEditMode(true)
	if tb.edit.Document().IsModified() {
		t.Fatal("entering edit mode marked the document dirty")
	}
	if err := os.WriteFile(path, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.fileChanged(tb)
	if !tb.external {
		t.Fatal("edit mode did not keep the change for confirmation")
	}
	if got := tb.edit.ToPlainText(); got != "one" {
		t.Fatalf("text replaced in edit mode: %q", got)
	}
	a.reload(tb)
	if got := tb.edit.ToPlainText(); got != "two" {
		t.Fatalf("reload did not apply: %q", got)
	}
}

func TestFileChangedReloadsWhenConfirmed(t *testing.T) {
	stubAskReload(t, true)
	a := newTestApp(t)
	path := writeFile(t, "w.txt", "one")
	a.openPaths([]string{path})
	tb := a.tabs[0]
	tb.edit.InsertPlainText("x")
	if err := os.WriteFile(path, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.fileChanged(tb)
	if got := tb.edit.ToPlainText(); got != "two" {
		t.Fatalf("confirmed reload did not apply: %q", got)
	}
	if tb.external {
		t.Fatal("confirmed reload left the tab marked external")
	}
}

package main

import (
	"strings"
	"testing"
)

func TestChangedRegion(t *testing.T) {
	got := changedRegion("a\nb\nc", "a\nB\nc")
	if !strings.Contains(got, "- b") || !strings.Contains(got, "+ B") {
		t.Fatalf("change not shown:\n%s", got)
	}
	if !strings.Contains(got, "  a") || !strings.Contains(got, "  c") {
		t.Fatalf("context missing:\n%s", got)
	}
	if strings.Contains(got, "- c") || strings.Contains(got, "+ c") {
		t.Fatalf("unchanged line marked:\n%s", got)
	}
	if !strings.Contains(got, "2 - b") || !strings.Contains(got, "2 + B") {
		t.Fatalf("changed line number missing:\n%s", got)
	}
}

func TestChangedRegionAppend(t *testing.T) {
	got := changedRegion("a\nb", "a\nb\nc")
	if !strings.Contains(got, "+ c") {
		t.Fatalf("appended line not shown:\n%s", got)
	}
	if strings.Contains(got, "- a") || strings.Contains(got, "- b") {
		t.Fatalf("existing lines reported changed:\n%s", got)
	}
}

func TestChangedRegionInsert(t *testing.T) {
	got := changedRegion("a\nc", "a\nb\nc")
	if !strings.Contains(got, "+ b") || strings.Contains(got, "- a") {
		t.Fatalf("insert not shown:\n%s", got)
	}
}

func TestChangedRegionFoldsTrailingRun(t *testing.T) {
	old := "start\n" + strings.Repeat("same\n", 40) + "last\n"
	got := changedRegion(old, strings.Replace(old, "start", "START", 1))
	if strings.Contains(got, "same") || strings.Contains(got, "last") {
		t.Fatalf("unchanged tail printed next to the fold:\n%s", got)
	}
	if !strings.Contains(got, "41 unchanged lines") {
		t.Fatalf("trailing run not folded whole:\n%s", got)
	}
}

func TestChangedRegionTrailingNewline(t *testing.T) {
	got := changedRegion("a\nb\n", "a\nb")
	if !strings.Contains(got, "no newline at end of the file") {
		t.Fatalf("lost final newline not shown:\n%s", got)
	}
	if strings.Contains(got, "no newline at end of your text") {
		t.Fatalf("newline reported on the wrong side:\n%s", got)
	}
	got = changedRegion("a\nb", "a\nb\n")
	if !strings.Contains(got, "no newline at end of your text") {
		t.Fatalf("gained final newline not shown:\n%s", got)
	}
	got = changedRegion("a\n", "a\n")
	if strings.Contains(got, "no newline") {
		t.Fatalf("equal endings reported as a difference:\n%s", got)
	}
}

func TestChangedRegionFoldsLongRuns(t *testing.T) {
	old := "start\n" + strings.Repeat("same\n", 40) + "end\n"
	got := changedRegion(old, strings.Replace(old, "end", "END", 1))
	if !strings.Contains(got, "unchanged lines") {
		t.Fatalf("long run not folded:\n%s", got)
	}
	if !strings.Contains(got, "- end") || !strings.Contains(got, "+ END") {
		t.Fatalf("change missing:\n%s", got)
	}
}

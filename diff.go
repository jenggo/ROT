package main

import (
	"fmt"
	"strings"
)

// diffContext is how many unchanged lines the preview keeps around a change.
const diffContext = 2

// maxDiffCells bounds the line-by-line comparison; past it the file is shown
// as wholly replaced rather than compared.
const maxDiffCells = 1 << 20

// maxDiffLines bounds how much the preview prints.
const maxDiffLines = 300

// markedLine is one line of a diff: '-' for the tab's text, '+' for the
// file's, ' ' for both.
type markedLine struct {
	text string
	mark byte
}

// lineNumbers numbers each diff line: the tab's line for its own lines and
// the context, the file's line for added ones.
func lineNumbers(lines []markedLine) []int {
	nums := make([]int, len(lines))
	oldNo, newNo := 1, 1
	for i, line := range lines {
		switch line.mark {
		case '+':
			nums[i] = newNo
			newNo++
		case '-':
			nums[i] = oldNo
			oldNo++
		default:
			nums[i] = oldNo
			oldNo++
			newNo++
		}
	}
	return nums
}

// diffLines compares two sets of lines, in order.
func diffLines(a, b []string) []markedLine {
	n, m := len(a), len(b)
	if (n+1)*(m+1) > maxDiffCells {
		out := make([]markedLine, 0, n+m)
		for _, line := range a {
			out = append(out, markedLine{mark: '-', text: line})
		}
		for _, line := range b {
			out = append(out, markedLine{mark: '+', text: line})
		}
		return out
	}
	// lcs[i*(m+1)+j] is the length of the longest common subsequence of
	// a[i:] and b[j:].
	lcs := make([]int32, (n+1)*(m+1))
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i*(m+1)+j] = lcs[(i+1)*(m+1)+j+1] + 1
			} else {
				lcs[i*(m+1)+j] = max(lcs[(i+1)*(m+1)+j], lcs[i*(m+1)+j+1])
			}
		}
	}
	out := make([]markedLine, 0, n+m)
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			out = append(out, markedLine{mark: ' ', text: a[i]})
			i++
			j++
		case lcs[(i+1)*(m+1)+j] >= lcs[i*(m+1)+j+1]:
			out = append(out, markedLine{mark: '-', text: a[i]})
			i++
		default:
			out = append(out, markedLine{mark: '+', text: b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, markedLine{mark: '-', text: a[i]})
	}
	for ; j < m; j++ {
		out = append(out, markedLine{mark: '+', text: b[j]})
	}
	return out
}

// contextBounds is how many lines of an unchanged run are printed before and
// after the fold. Context belongs to a change, so a run that ends the file is
// folded whole: its last lines sit nowhere near the change above it.
func contextBounds(start, end, total, count int) (head, tail int) {
	switch {
	case count <= diffContext:
		return count, 0
	case end == total:
		return 0, 0
	case start == 0:
		return 0, diffContext
	}
	return diffContext, diffContext
}

// writeEnding marks a text whose last line has no newline, since that change
// shows up in no line of the diff.
func writeEnding(out *strings.Builder, width int, lines []string, ends bool, label string) {
	if ends || len(lines) == 0 {
		return
	}
	fmt.Fprintf(out, "%*d \\ no newline at end of %s\n", width, len(lines), label)
}

// splitText splits text into lines and reports whether it ends with a newline.
// Splitting on "\n" alone leaves a final empty element that is not a line, and
// loses the one fact the diff needs to tell the two endings apart.
func splitText(text string) ([]string, bool) {
	if text == "" {
		return nil, false
	}
	if !strings.HasSuffix(text, "\n") {
		return strings.Split(text, "\n"), false
	}
	return strings.Split(text[:len(text)-1], "\n"), true
}

// changedRegion describes where oldText and newText differ, with a couple of
// lines of context and long unchanged runs folded away. Each line carries the
// line number it has in the tab's text or in the file.
func changedRegion(oldText, newText string) string {
	oldLines, oldEnds := splitText(oldText)
	newLines, newEnds := splitText(newText)
	lines := diffLines(oldLines, newLines)
	nums := lineNumbers(lines)
	width := len(fmt.Sprint(max(len(oldLines), len(newLines))))

	var out strings.Builder
	printed := 0
	for i := 0; i < len(lines) && printed < maxDiffLines; {
		if lines[i].mark != ' ' {
			fmt.Fprintf(&out, "%*d %c %s\n", width, nums[i], lines[i].mark, lines[i].text)
			printed++
			i++
			continue
		}
		run := i
		for run < len(lines) && lines[run].mark == ' ' {
			run++
		}
		count := run - i
		head, tail := contextBounds(i, run, len(lines), count)
		for k := range head {
			fmt.Fprintf(&out, "%*d   %s\n", width, nums[i+k], lines[i+k].text)
			printed++
		}
		if folded := count - head - tail; folded > 0 {
			fmt.Fprintf(&out, "%*s … %d unchanged lines\n", width, "", folded)
			printed++
		}
		for k := run - tail; k < run; k++ {
			fmt.Fprintf(&out, "%*d   %s\n", width, nums[k], lines[k].text)
			printed++
		}
		i = run
	}
	// A change of nothing but the final newline leaves no line to mark.
	writeEnding(&out, width, oldLines, oldEnds, "your text")
	writeEnding(&out, width, newLines, newEnds, "the file")
	if printed >= maxDiffLines {
		out.WriteString("… (diff truncated)\n")
	}
	return out.String()
}

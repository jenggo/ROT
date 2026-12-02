package main

import (
	"fmt"
	"path/filepath"

	qt "github.com/mappu/miqt/qt6"
)

// renderMarkdown shows the tab's text as rendered Markdown, unless it already
// shows that text.
func (a *app) renderMarkdown(t *tab) {
	if t.md == nil {
		browser := qt.NewQTextBrowser(t.page.QWidget)
		browser.SetOpenLinks(false)
		browser.OnAnchorClicked(a.followLink)
		browser.Document().SetDocumentMargin(16)
		t.md = browser
		t.page.AddWidget(browser.QWidget)
		a.setupMarkdown(t)
	}
	text := t.edit.ToPlainText()
	if text == t.mdText {
		return
	}
	t.mdText = text
	t.md.Document().SetBaseUrl(qt.QUrl_FromLocalFile(filepath.Dir(t.path)))
	t.md.Document().SetMarkdown(text)
}

// setupMarkdown gives a tab's page the palette's colors, the window's prose
// font at the configured size, and the editor's family for code. A stylesheet
// is what colors a rendered document; its palette alone does not.
func (a *app) setupMarkdown(t *tab) {
	family := "monospace"
	if a.settings.Font != "" {
		family = fmt.Sprintf("%q", a.settings.Font)
	}
	t.md.SetStyleSheet(fmt.Sprintf("QTextBrowser { color: %s; background-color: %s; }", a.pal.text, a.pal.background))
	t.md.Document().SetDefaultFont(a.markdownFont())
	t.md.Document().SetDefaultStyleSheet(fmt.Sprintf("pre, code { font-family: %s; }\npre { background-color: #88888833; }\n", family))
}

// styleMarkdown re-styles a rendered page and renders it again, since a
// document keeps the font and stylesheet it was rendered with.
func (a *app) styleMarkdown(t *tab) {
	if t.md == nil {
		return
	}
	a.setupMarkdown(t)
	t.mdText = ""
	a.renderMarkdown(t)
}

// markdownFont is the page's prose font: the window's, at the settings size.
func (a *app) markdownFont() *qt.QFont {
	f := a.win.Font()
	f.SetPointSizeF(float64(a.settings.Size))
	return f
}

// followLink opens a clicked link: a local file in a tab, anything else with
// the desktop's handler.
func (a *app) followLink(url *qt.QUrl) {
	if !url.IsLocalFile() {
		qt.QDesktopServices_OpenUrl(url)
		return
	}
	a.showRejected(a.openPaths([]string{url.ToLocalFile()}))
}

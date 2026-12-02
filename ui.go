package main

import (
	"fmt"
	"slices"

	qt "github.com/mappu/miqt/qt6"
)

// tabStyle draws the strip as one run of tabs divided by a line each, with the
// open one filled with the pane's color. Colors come from the palette so the
// strip follows the desktop's light or dark theme.
func tabStyle(p *qt.QPalette) string {
	c := func(role qt.QPalette__ColorRole) string {
		return p.Color(qt.QPalette__Active, role).Name()
	}
	return "QTabBar::tab {" +
		" background: " + c(qt.QPalette__Window) + ";" +
		" color: " + c(qt.QPalette__PlaceholderText) + ";" +
		" border-right: 1px solid " + c(qt.QPalette__Mid) + ";" +
		" padding: 5px 10px;" +
		" }" +
		" QTabBar::tab:selected {" +
		" background: " + c(qt.QPalette__Base) + ";" +
		" color: " + c(qt.QPalette__WindowText) + ";" +
		" }" +
		" QToolButton { border: none; background: transparent; }" +
		" QToolButton:hover { background: " + c(qt.QPalette__Mid) + "; border-radius: 9px; }"
}

// setCloseButton puts the tab's close button inside it. The styled close
// subcontrol takes no clicks; a real button hovers and clicks as it should.
// The button sits in a holder with a margin, so it clears the tab's edge.
func (a *app) setCloseButton(i int, t *tab) {
	bar := a.tabsUI.TabBar()
	holder := qt.NewQWidget(bar.QWidget)
	layout := qt.NewQHBoxLayout(holder)
	layout.SetContentsMargins(0, 0, 6, 0)
	btn := qt.NewQToolButton(holder)
	btn.SetIcon(qt.QIcon_FromTheme("window-close"))
	btn.SetIconSize(qt.NewQSize2(16, 16))
	btn.SetAutoRaise(true)
	btn.SetFocusPolicy(qt.NoFocus)
	btn.SetFixedSize(qt.NewQSize2(18, 18))
	btn.OnClicked(func() {
		if j := slices.Index(a.tabs, t); j >= 0 {
			a.requestClose(j)
		}
	})
	layout.AddWidget(btn.QWidget)
	t.close = btn
	bar.SetTabButton(i, qt.QTabBar__RightSide, holder)
}

// wrapMode maps the word-wrap setting to Qt's line wrap mode.
func wrapMode(wrap bool) qt.QPlainTextEdit__LineWrapMode {
	if wrap {
		return qt.QPlainTextEdit__WidgetWidth
	}
	return qt.QPlainTextEdit__NoWrap
}

// initWindow builds the window, its tabs, menus and shortcuts. The tabs are
// added later, as the session and the command line are read.
func (a *app) initWindow() {
	win := qt.NewQMainWindow(nil)
	win.SetWindowTitle("rot")
	win.Resize(1000, 700)
	pm := qt.NewQPixmap()
	if pm.LoadFromDataWithData(appIcon) {
		win.SetWindowIcon(qt.NewQIcon2(pm))
	}
	a.win = win
	a.refreshPalette()

	a.tabsUI = qt.NewQTabWidget(win.QWidget)
	a.tabsUI.SetDocumentMode(true)
	// Tabs sized to their text, drawn as separate blocks. The strip takes no
	// focus: Breeze marks a focused tab with an underline, and typing belongs
	// in the page. The bar is built here because the one the tab widget makes
	// for itself cannot be given a handler in Go, and the wheel needs one.
	bar := qt.NewQTabBar(a.tabsUI.QWidget)
	a.tabsUI.SetTabBar(bar)
	bar.SetExpanding(false)
	bar.SetFocusPolicy(qt.NoFocus)
	bar.OnWheelEvent(a.wheelTabs)
	a.tabsUI.SetStyleSheet(tabStyle(a.tabsUI.Palette()))
	a.tabsUI.OnCurrentChanged(a.currentChanged)

	a.empty = qt.NewQLabel(win.QWidget)
	a.empty.SetText("Open a file to start (Ctrl+O)")
	a.empty.SetAlignment(qt.AlignCenter)

	a.stack = qt.NewQStackedWidget(win.QWidget)
	a.stack.AddWidget(a.tabsUI.QWidget)
	a.stack.AddWidget(a.empty.QWidget)
	win.SetCentralWidget(a.stack.QWidget)

	win.SetStatusBar(qt.NewQStatusBar(win.QWidget))
	a.status = win.StatusBar()

	a.buildMenus()
	a.buildShortcuts()

	win.OnCloseEvent(func(super func(*qt.QCloseEvent), e *qt.QCloseEvent) {
		a.saveSession()
		super(e)
	})
}

// askReloadDialog shows what changed on disk and asks whether to replace the
// tab's text with the file's. Keep editing is the default, as it loses
// nothing.
func (a *app) askReloadDialog(t *tab, incoming string) bool {
	return a.buildReloadDialog(t, incoming).Exec() == 1
}

// buildReloadDialog builds the dialog askReloadDialog runs.
func (a *app) buildReloadDialog(t *tab, incoming string) *qt.QDialog {
	dialog := qt.NewQDialog(a.win.QWidget)
	dialog.SetWindowTitle("File changed on disk")
	dialog.SetMinimumSize2(760, 320)
	column := qt.NewQVBoxLayout(dialog.QWidget)
	column.AddWidget(qt.NewQLabel5(t.name()+" changed on disk while you were editing it.\n\u2212 is your text, + is the file; the numbers are their line numbers.", dialog.QWidget).QWidget)

	view := qt.NewQPlainTextEdit(dialog.QWidget)
	view.SetReadOnly(true)
	view.SetFont(qt.QFontDatabase_SystemFont(qt.QFontDatabase__FixedFont))
	view.SetPlainText(changedRegion(t.edit.ToPlainText(), incoming))
	column.AddWidget(view.QWidget)

	row := qt.NewQHBoxLayout(dialog.QWidget)
	row.AddStretch()
	keep := qt.NewQPushButton5("Keep editing", dialog.QWidget)
	keep.SetDefault(true)
	keep.OnClicked(func() { dialog.Reject() })
	row.AddWidget(keep.QWidget)
	reload := qt.NewQPushButton5("Reload", dialog.QWidget)
	reload.OnClicked(func() { dialog.Accept() })
	row.AddWidget(reload.QWidget)
	column.AddLayout(row.QLayout)
	return dialog
}

// systemFontLabel is the font picker's entry for the system's monospaced font.
const systemFontLabel = "System Monospace"

// monoFamilies lists the system's monospaced families, sorted, for the font
// picker.
func monoFamilies() []string {
	var families []string
	for _, family := range qt.QFontDatabase_Families() {
		if qt.QFontDatabase_IsFixedPitch(family) {
			families = append(families, family)
		}
	}
	slices.Sort(families)
	return families
}

// settingsDialog shows the settings. Each picker applies its change at once,
// to every open tab, as the mygo build did.
func (a *app) settingsDialog() {
	a.buildSettingsDialog().Exec()
}

// buildSettingsDialog builds the dialog settingsDialog runs.
func (a *app) buildSettingsDialog() *qt.QDialog {
	dlg := qt.NewQDialog(a.win.QWidget)
	dlg.SetWindowTitle("Settings")
	column := qt.NewQVBoxLayout(dlg.QWidget)
	form := qt.NewQFormLayout2()
	column.AddLayout(form.QLayout)

	font := qt.NewQComboBox(dlg.QWidget)
	font.AddItem(systemFontLabel)
	font.AddItems(monoFamilies())
	font.SetCurrentIndex(max(font.FindText(a.settings.Font), 0))
	form.AddRow3("Font", font.QWidget)
	font.OnCurrentIndexChanged(func(int) {
		label := font.CurrentText()
		if label == systemFontLabel {
			label = ""
		}
		a.settings.Font = label
		a.applyStyle()
		a.saveSettings()
	})

	sizes := make([]string, len(fontSizes))
	for i, s := range fontSizes {
		sizes[i] = fmt.Sprintf("%g", s)
	}
	size := qt.NewQComboBox(dlg.QWidget)
	size.AddItems(sizes)
	size.SetCurrentIndex(size.FindText(fmt.Sprintf("%g", a.settings.Size)))
	form.AddRow3("Font Size", size.QWidget)
	size.OnCurrentIndexChanged(func(i int) {
		if i < 0 || i >= len(fontSizes) {
			return
		}
		a.settings.Size = fontSizes[i]
		a.applyStyle()
		a.saveSettings()
	})

	theme := qt.NewQComboBox(dlg.QWidget)
	theme.AddItems(themeNames)
	theme.SetCurrentIndex(max(theme.FindText(a.settings.Theme), 0))
	form.AddRow3("Theme", theme.QWidget)
	theme.OnCurrentIndexChanged(func(int) {
		a.settings.Theme = theme.CurrentText()
		a.applyTheme()
		a.saveSettings()
	})

	row := qt.NewQHBoxLayout(dlg.QWidget)
	row.AddStretch()
	done := qt.NewQPushButton5("Close", dlg.QWidget)
	done.SetDefault(true)
	done.OnClicked(func() { dlg.Accept() })
	row.AddWidget(done.QWidget)
	column.AddLayout(row.QLayout)
	return dlg
}

// wheelTabs steps to the next or previous tab with the wheel over the strip,
// as browsers do; Qt's tab bar has no offset to scroll instead.
func (a *app) wheelTabs(super func(*qt.QWheelEvent), ev *qt.QWheelEvent) {
	switch d := ev.AngleDelta().Y(); {
	case d < 0:
		a.switchTab(1)
	case d > 0:
		a.switchTab(-1)
	default:
		super(ev)
	}
}

// buildMenus builds the menu bar with the app's shortcuts and view options.
func (a *app) buildMenus() {
	bar := a.win.MenuBar()

	file := bar.AddMenuWithTitle("File")
	a.menuItem(file, "New", "Ctrl+N", func() { a.newNote() })
	a.menuItem(file, "Open\u2026", "Ctrl+O", func() { a.openDialog() })
	a.menuItem(file, "Save", "Ctrl+S", func() { a.saveActiveTab() })
	file.AddSeparator()

	a.editItem = file.AddActionWithText("Edit Mode")
	a.editItem.SetCheckable(true)
	a.editItem.SetShortcut(qt.NewQKeySequence2("Ctrl+E"))
	a.editItem.OnTriggeredWithChecked(func(on bool) { a.setEditMode(on) })

	file.AddSeparator()
	a.menuItem(file, "Close Tab", "Ctrl+W", func() { a.closeActiveTab() })
	file.AddSeparator()
	a.menuItem(file, "Quit", "Ctrl+Q", func() { a.win.Close() })

	view := bar.AddMenuWithTitle("View")
	wrap := view.AddActionWithText("Word Wrap")
	wrap.SetCheckable(true)
	wrap.SetChecked(a.settings.Wrap)
	wrap.OnTriggeredWithChecked(func(on bool) {
		a.settings.Wrap = on
		a.saveSettings()
		a.applyStyle()
	})
	view.AddSeparator()
	a.menuItem(view, "Settings\u2026", "Ctrl+,", func() { a.settingsDialog() })
}

// menuItem adds an action with a shortcut to menu.
func (a *app) menuItem(menu *qt.QMenu, label, shortcut string, fn func()) {
	act := menu.AddAction3(label, qt.NewQKeySequence2(shortcut))
	act.OnTriggered(fn)
}

// buildShortcuts binds the tab switching keys. Ctrl+Tab belongs to the
// desktop on KDE, so tabs switch on the arrows and the page keys, as
// browsers' do.
func (a *app) buildShortcuts() {
	a.shortcut("Ctrl+Right", func() { a.switchTab(1) })
	a.shortcut("Ctrl+Left", func() { a.switchTab(-1) })
	// Qt parses "PageDown" as an unknown key; the name it knows is "PgDown".
	a.shortcut("Ctrl+PgDown", func() { a.switchTab(1) })
	a.shortcut("Ctrl+PgUp", func() { a.switchTab(-1) })
}

// shortcut binds key to fn for the window.
func (a *app) shortcut(key string, fn func()) {
	sc := qt.NewQShortcut(a.win.QObject)
	sc.SetKey(qt.NewQKeySequence2(key))
	sc.OnActivated(fn)
}

// ask shows a message box with the given buttons and returns the index of the
// one chosen, or -1 when the box was closed.
func (a *app) ask(title, text string, buttons ...string) int {
	box := qt.NewQMessageBox(a.win.QWidget)
	box.SetWindowTitle(title)
	box.SetText(text)
	made := make([]*qt.QPushButton, len(buttons))
	for i, label := range buttons {
		role := qt.QMessageBox__RejectRole
		switch {
		case i == 0:
			role = qt.QMessageBox__AcceptRole
		case i == 1 && len(buttons) > 2:
			role = qt.QMessageBox__DestructiveRole
		}
		made[i] = box.AddButton2(label, role)
	}
	box.Exec()
	clicked := box.ClickedButton()
	for i, b := range made {
		if clicked != nil && b.UnsafePointer() == clicked.UnsafePointer() {
			return i
		}
	}
	return -1
}

// errorDialog reports a failure.
func errorDialog(parent *qt.QMainWindow, title, text string) {
	qt.QMessageBox_Warning(parent.QWidget, title, text)
}

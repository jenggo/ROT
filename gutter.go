package main

import (
	"fmt"

	qt "github.com/mappu/miqt/qt6"
)

// newGutter puts a line number column at the left of ed and returns it.
func newGutter(ed *qt.QPlainTextEdit, pal *palette) *qt.QWidget {
	area := qt.NewQWidget(ed.QWidget)
	area.SetFont(ed.Font())
	resizeGutter(ed, area)

	ed.OnBlockCountChanged(func(int) {
		resizeGutter(ed, area)
		area.Update()
	})
	ed.OnUpdateRequest(func(_ *qt.QRect, _ int) { area.Update() })
	ed.OnResizeEvent(func(super func(*qt.QResizeEvent), event *qt.QResizeEvent) {
		super(event)
		resizeGutter(ed, area)
	})
	area.OnPaintEvent(func(_ func(*qt.QPaintEvent), event *qt.QPaintEvent) {
		paintGutter(ed, area, pal, event)
	})
	return area
}

// gutterWidth is as wide as the line count needs, plus a margin.
func gutterWidth(ed *qt.QPlainTextEdit) int {
	digits := len(fmt.Sprint(ed.BlockCount()))
	return ed.FontMetrics().HorizontalAdvance("9")*digits + 12
}

// resizeGutter keeps the column at the left of the editor's viewport.
func resizeGutter(ed *qt.QPlainTextEdit, area *qt.QWidget) {
	width := gutterWidth(ed)
	ed.SetViewportMargins(width, 0, 0, 0)
	rect := ed.ContentsRect()
	area.SetGeometry(rect.X(), rect.Y(), width, rect.Height())
}

// paintGutter draws a number for each visible block.
func paintGutter(ed *qt.QPlainTextEdit, area *qt.QWidget, pal *palette, event *qt.QPaintEvent) {
	painter := qt.NewQPainter2(area.QPaintDevice)
	defer painter.End()
	painter.FillRect6(event.Rect(), qt.NewQColor6(pal.background))
	painter.SetPen(qt.NewQColor6(pal.lineNumber))

	block := ed.FirstVisibleBlock()
	geom := ed.BlockBoundingGeometry(&block)
	offset := ed.ContentOffset()
	top := geom.TranslatedWithQPointF(&offset).Top()
	bottom := float64(event.Rect().Bottom())
	for block.IsValid() && top <= bottom {
		rect := ed.BlockBoundingRect(&block)
		height := rect.Height()
		box := qt.NewQRectF4(0, top, float64(gutterWidth(ed)-6), height)
		painter.DrawText5(box, int(qt.AlignRight)|int(qt.AlignVCenter), fmt.Sprint(block.BlockNumber()+1))
		block = *block.Next()
		top += height
	}
}

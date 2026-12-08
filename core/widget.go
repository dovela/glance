package core

import (
	"image"
	"sync"

	ui "github.com/gizak/termui/v3"
	"github.com/mattn/go-runewidth"
)

// TextView renders plain text lines directly into a termui buffer without
// style-tag parsing or internal word-wrap truncation.
type TextView struct {
	sync.Mutex
	rect        image.Rectangle
	Lines       []string
	TextStyle   ui.Style
	BorderStyle ui.Style
	Border      bool
}

// NewTextView creates a TextView with default foreground and border styles.
func NewTextView() *TextView {
	return &TextView{
		TextStyle:   ui.NewStyle(ui.ColorWhite),
		BorderStyle: ui.NewStyle(ui.ColorCyan),
	}
}

// GetRect implements the ui.Drawable interface.
func (tv *TextView) GetRect() image.Rectangle {
	return tv.rect
}

// SetRect implements the ui.Drawable interface.
func (tv *TextView) SetRect(x1, y1, x2, y2 int) {
	tv.rect = image.Rect(x1, y1, x2, y2)
}

// Draw implements the ui.Drawable interface.
func (tv *TextView) Draw(buf *ui.Buffer) {
	inner := tv.rect
	if tv.Border && tv.rect.Dx() >= 3 && tv.rect.Dy() >= 3 {
		tv.drawBorder(buf)
		inner = image.Rect(tv.rect.Min.X+1, tv.rect.Min.Y+1, tv.rect.Max.X-1, tv.rect.Max.Y-1)
	}

	if inner.Dx() <= 0 || inner.Dy() <= 0 {
		return
	}

	for rowIdx, line := range tv.Lines {
		y := inner.Min.Y + rowIdx
		if y >= inner.Max.Y {
			break
		}
		x := inner.Min.X
		for _, ch := range line {
			w := runewidth.RuneWidth(ch)
			if w <= 0 {
				continue
			}
			if x+w > inner.Max.X {
				break
			}
			buf.SetCell(ui.NewCell(ch, tv.TextStyle), image.Pt(x, y))
			x += w
		}
	}
}

func (tv *TextView) drawBorder(buf *ui.Buffer) {
	verticalCell := ui.Cell{Rune: ui.VERTICAL_LINE, Style: tv.BorderStyle}
	horizontalCell := ui.Cell{Rune: ui.HORIZONTAL_LINE, Style: tv.BorderStyle}

	buf.Fill(horizontalCell, image.Rect(tv.rect.Min.X, tv.rect.Min.Y, tv.rect.Max.X, tv.rect.Min.Y+1))
	buf.Fill(horizontalCell, image.Rect(tv.rect.Min.X, tv.rect.Max.Y-1, tv.rect.Max.X, tv.rect.Max.Y))
	buf.Fill(verticalCell, image.Rect(tv.rect.Min.X, tv.rect.Min.Y, tv.rect.Min.X+1, tv.rect.Max.Y))
	buf.Fill(verticalCell, image.Rect(tv.rect.Max.X-1, tv.rect.Min.Y, tv.rect.Max.X, tv.rect.Max.Y))

	buf.SetCell(ui.Cell{Rune: ui.TOP_LEFT, Style: tv.BorderStyle}, tv.rect.Min)
	buf.SetCell(ui.Cell{Rune: ui.TOP_RIGHT, Style: tv.BorderStyle}, image.Pt(tv.rect.Max.X-1, tv.rect.Min.Y))
	buf.SetCell(ui.Cell{Rune: ui.BOTTOM_LEFT, Style: tv.BorderStyle}, image.Pt(tv.rect.Min.X, tv.rect.Max.Y-1))
	buf.SetCell(ui.Cell{Rune: ui.BOTTOM_RIGHT, Style: tv.BorderStyle}, tv.rect.Max.Sub(image.Pt(1, 1)))
}

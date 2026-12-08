package core

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TimothyYe/glance/lib"
	"github.com/TimothyYe/glance/reader"
	ui "github.com/gizak/termui/v3"
	"github.com/mattn/go-runewidth"
)

func readBufferRow(buf *ui.Buffer, y, minX, maxX int) string {
	var b strings.Builder
	for x := minX; x < maxX; {
		c := buf.GetCell(image.Pt(x, y))
		b.WriteRune(c.Rune)
		w := runewidth.RuneWidth(c.Rune)
		if w < 1 {
			w = 1
		}
		x += w
	}
	return strings.TrimRight(b.String(), " ")
}

func newTestReader(t *testing.T, content string) *reader.TxtReader {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	p := filepath.Join(t.TempDir(), "test.txt")
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	tr := reader.NewTxtReader()
	if err := tr.Load(p); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	return tr
}

func TestTextViewDrawPreservesBracketsAndClipsHeight(t *testing.T) {
	tv := NewTextView()
	tv.Lines = []string{
		"[技能][火球]伤害[100]",
		"[注](见下文) 以及未闭合[系统提示",
		"第三行应当被裁剪",
	}
	tv.SetRect(0, 0, 40, 2)

	buf := ui.NewBuffer(image.Rect(0, 0, 40, 2))
	tv.Draw(buf)

	if got := readBufferRow(buf, 0, 0, 40); got != tv.Lines[0] {
		t.Fatalf("row 0 mismatch: got %q, want %q", got, tv.Lines[0])
	}
	if got := readBufferRow(buf, 1, 0, 40); got != tv.Lines[1] {
		t.Fatalf("row 1 mismatch: got %q, want %q", got, tv.Lines[1])
	}
}

func TestTextViewDrawBorderlessAtHeightOneAndBorderModes(t *testing.T) {
	tv := NewTextView()
	tv.Lines = []string{"单行显示正常", "第二行"}
	tv.Border = false
	tv.SetRect(0, 0, 20, 1)

	buf := ui.NewBuffer(image.Rect(0, 0, 20, 1))
	tv.Draw(buf)
	if got := readBufferRow(buf, 0, 0, 20); got != "单行显示正常" {
		t.Fatalf("height-1 borderless mismatch: got %q", got)
	}

	tv.Border = true
	tv.SetRect(0, 0, 16, 3)
	tv.Lines = []string{"边框内文本"}
	bufBorder := ui.NewBuffer(image.Rect(0, 0, 16, 3))
	tv.Draw(bufBorder)

	if c := bufBorder.GetCell(image.Pt(0, 0)).Rune; c != ui.TOP_LEFT {
		t.Fatalf("expected TOP_LEFT border corner, got %q", c)
	}
	if got := readBufferRow(bufBorder, 1, 1, 15); got != "边框内文本" {
		t.Fatalf("bordered inner text mismatch: got %q", got)
	}
}

func TestComputeLayoutAndBorderFallback(t *testing.T) {
	// Borderless at height 1 uses full width and 1 visible line.
	l1 := computeLayout(30, 1, 5, 0, false)
	if l1.contentWidth != 30 || l1.visibleLines != 1 || l1.borderActive {
		t.Fatalf("unexpected height-1 borderless layout: %+v", l1)
	}

	// Border requested at height 1 falls back to borderless so text remains readable.
	l2 := computeLayout(30, 1, 1, 0, true)
	if l2.borderActive || l2.contentWidth != 30 || l2.visibleLines != 1 {
		t.Fatalf("expected borderless fallback at height 1, got %+v", l2)
	}

	// Border active at >= 4x3 reserves 2 columns and 2 rows.
	l3 := computeLayout(30, 5, 2, 4, true)
	if !l3.borderActive || l3.availableWidth != 28 || l3.contentWidth != 24 || l3.visibleLines != 2 || l3.boxW != 26 || l3.boxH != 4 {
		t.Fatalf("unexpected bordered layout: %+v", l3)
	}

	// Right margin clamps so at least 2 columns (1 CJK char) remain when possible.
	l4 := computeLayout(20, 4, 1, 99, false)
	if l4.effectiveRightMargin != 18 || l4.contentWidth != 2 {
		t.Fatalf("expected clamped contentWidth 2, got %+v", l4)
	}
}

func TestAdjustRightMarginPersistsAndWidensImmediatelyInNarrowTerminal(t *testing.T) {
	tr := newTestReader(t, "一二三四五六七八九十甲乙丙丁")
	cfgPath := filepath.Join(t.TempDir(), ".glance", "config.json")

	// Start with a large saved rightMargin=60 in a wide terminal, now opened in a 20-col terminal.
	a := newApp(tr, Options{Lines: 1}, 20, 5, 60, cfgPath)
	a.applyLayout()
	if got := a.currentLayout().contentWidth; got != 2 {
		t.Fatalf("expected clamped contentWidth 2 in narrow terminal, got %d", got)
	}

	// First '+' press must widen immediately from 2 to 4, not stay at 58 margin!
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "+"})
	if got := a.currentLayout().contentWidth; got != 4 {
		t.Fatalf("expected immediate widen to 4 on first '+', got %d (margin=%d)", got, a.rightMargin)
	}
	if a.rightMargin != 16 {
		t.Fatalf("expected persisted rightMargin 16, got %d", a.rightMargin)
	}

	loaded, err := lib.LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if loaded.RightMargin != 16 {
		t.Fatalf("expected config file RightMargin 16, got %d", loaded.RightMargin)
	}

	// '-' narrows back to 2, and a second '-' cannot drop below 2.
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "-"})
	if got := a.currentLayout().contentWidth; got != 2 {
		t.Fatalf("expected narrow back to 2, got %d", got)
	}
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "_"})
	if got := a.currentLayout().contentWidth; got != 2 {
		t.Fatalf("expected min contentWidth 2, got %d", got)
	}
}

func TestEventNavigationPagingResizeAndBossMode(t *testing.T) {
	tr := newTestReader(t, "L1\nL2\nL3\nL4\nL5\nL6\n")
	cfgPath := filepath.Join(t.TempDir(), ".glance", "config.json")
	a := newApp(tr, Options{Lines: 2}, 40, 5, 0, cfgPath)
	a.applyLayout()

	// Page down with Space in 2-line mode moves by 2 lines.
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "<Space>"})
	if got := tr.CurrentPos(); got != 2 {
		t.Fatalf("expected Space to advance 2 lines to pos 2, got %d", got)
	}

	// Page up with PageUp moves back 2 lines.
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "<PageUp>"})
	if got := tr.CurrentPos(); got != 0 {
		t.Fatalf("expected PageUp to move back to pos 0, got %d", got)
	}

	// 1-based Goto: 3G jumps to index 2 ("L3").
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "3"})
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "G"})
	if got := tr.Current(); got != "L3" {
		t.Fatalf("expected 3G to land on L3, got %q", got)
	}

	// 2k moves back exactly 2 lines to index 0 ("L1").
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "2"})
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "k"})
	if got := tr.Current(); got != "L1" {
		t.Fatalf("expected 2k to land on L1, got %q", got)
	}

	// Lone 'g' followed by 'j' cancels pending 'g' and moves down 1 line cleanly.
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "g"})
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "j"})
	if got := tr.Current(); got != "L2" || a.pendingG {
		t.Fatalf("expected lone g then j to move to L2 without pendingG, got %q (pendingG=%v)", got, a.pendingG)
	}

	// Help overlay dismisses on navigation.
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "?"})
	if !a.showHelp {
		t.Fatal("expected '?' to enable help overlay")
	}
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "j"})
	if a.showHelp || tr.Current() != "L3" {
		t.Fatalf("expected j to dismiss help and advance to L3, got showHelp=%v line=%q", a.showHelp, tr.Current())
	}

	// Enable border + timer, then enter Boss Mode: pauses timer, locks navigation, hides border.
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "f"})
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "t"})
	defer a.stopTimer()

	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "b"})
	if !a.bossMode || a.timerOn || !a.timerPausedByBoss || a.view.Border || a.view.Lines[0] != fakeShell {
		t.Fatalf("unexpected Boss Mode state: boss=%v timerOn=%v paused=%v border=%v lines=%#v",
			a.bossMode, a.timerOn, a.timerPausedByBoss, a.view.Border, a.view.Lines)
	}

	// Navigation and ticks are ignored while in Boss Mode.
	posBefore := tr.CurrentPos()
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "j"})
	a.handleTick()
	if tr.CurrentPos() != posBefore {
		t.Fatalf("expected Boss Mode to lock position at %d, got %d", posBefore, tr.CurrentPos())
	}

	// Exit Boss Mode restores border and timer.
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "b"})
	if a.bossMode || !a.timerOn || !a.view.Border || tr.Current() != "L3" {
		t.Fatalf("expected Boss Mode exit to restore border & timer: boss=%v timerOn=%v border=%v line=%q",
			a.bossMode, a.timerOn, a.view.Border, tr.Current())
	}
}

func TestResizeEventRewrapsAndPreservesAnchor(t *testing.T) {
	tr := newTestReader(t, "第一段比较短。\n第二段包含足够多的中文内容用于在终端变窄或变宽时验证重排和锚点稳定性。\n")
	cfgPath := filepath.Join(t.TempDir(), ".glance", "config.json")
	a := newApp(tr, Options{Lines: 1}, 40, 3, 0, cfgPath)
	a.applyLayout()

	// Move to paragraph 1.
	a.handleEvent(ui.Event{Type: ui.KeyboardEvent, ID: "j"})
	if !strings.HasPrefix(tr.Current(), "第二段") {
		t.Fatalf("expected second paragraph, got %q", tr.Current())
	}

	// Resize narrower to 12 columns.
	a.handleEvent(ui.Event{
		Type:    ui.ResizeEvent,
		ID:      "<Resize>",
		Payload: ui.Resize{Width: 12, Height: 3},
	})
	if got := a.currentLayout().contentWidth; got != 12 {
		t.Fatalf("expected contentWidth 12 after resize, got %d", got)
	}
	if w := runewidth.StringWidth(a.view.Lines[0]); w > 12 {
		t.Fatalf("rendered line exceeds resized width 12: %q (%d)", a.view.Lines[0], w)
	}
	if !strings.HasPrefix(a.view.Lines[0], "第二段") {
		t.Fatalf("expected anchor to stay at start of second paragraph, got %q", a.view.Lines[0])
	}
}

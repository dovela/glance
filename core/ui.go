package core

import (
	"log"
	"time"

	"github.com/TimothyYe/glance/lib"
	"github.com/TimothyYe/glance/reader"
	ui "github.com/gizak/termui/v3"
)

// Options configures runtime behavior for the TUI reader.
type Options struct {
	Lines int
}

type viewportLayout struct {
	borderActive         bool
	availableWidth       int
	maxRightMargin       int
	effectiveRightMargin int
	contentWidth         int
	visibleLines         int
	boxW                 int
	boxH                 int
}

var colorPalette = []ui.Color{
	ui.ColorWhite,
	ui.ColorRed,
	ui.ColorGreen,
	ui.ColorYellow,
	ui.ColorBlue,
	ui.ColorMagenta,
	ui.ColorCyan,
}

type app struct {
	view              *TextView
	reader            reader.Reader
	termW             int
	termH             int
	desiredLines      int
	rightMargin       int
	configPath        string
	saveConfig        func(string, lib.Config) error
	showBorder        bool
	showHelp          bool
	showProgress      bool
	bossMode          bool
	atEOFNotice       bool
	pendingG          bool
	timerOn           bool
	timerPausedByBoss bool
	ticker            *time.Ticker
	rowNumber         string
	colorIndex        int
}

func computeLayout(termW, termH, desiredLines, rightMargin int, showBorder bool) viewportLayout {
	if termW < 1 {
		termW = 1
	}
	if termH < 1 {
		termH = 1
	}
	if desiredLines < 1 {
		desiredLines = 1
	}
	if rightMargin < 0 {
		rightMargin = 0
	}

	borderActive := showBorder && termW >= 4 && termH >= 3
	availableWidth := termW
	visibleLines := desiredLines
	if borderActive {
		availableWidth = termW - 2
		if visibleLines > termH-2 {
			visibleLines = termH - 2
		}
	} else if visibleLines > termH {
		visibleLines = termH
	}
	if visibleLines < 1 {
		visibleLines = 1
	}

	maxRightMargin := availableWidth - minContentWidth
	if maxRightMargin < 0 {
		maxRightMargin = 0
	}

	effectiveRightMargin := rightMargin
	if effectiveRightMargin > maxRightMargin {
		effectiveRightMargin = maxRightMargin
	}

	contentWidth := availableWidth - effectiveRightMargin
	if contentWidth < 1 {
		contentWidth = 1
	}

	boxW := contentWidth
	boxH := visibleLines
	if borderActive {
		boxW = contentWidth + 2
		boxH = visibleLines + 2
	}

	return viewportLayout{
		borderActive:         borderActive,
		availableWidth:       availableWidth,
		maxRightMargin:       maxRightMargin,
		effectiveRightMargin: effectiveRightMargin,
		contentWidth:         contentWidth,
		visibleLines:         visibleLines,
		boxW:                 boxW,
		boxH:                 boxH,
	}
}

func newApp(gr reader.Reader, opts Options, termW, termH, rightMargin int, configPath string) *app {
	desired := opts.Lines
	if desired < 1 {
		desired = 1
	}
	if rightMargin < 0 {
		rightMargin = 0
	}

	view := NewTextView()
	view.TextStyle.Fg = colorPalette[0]

	return &app{
		view:         view,
		reader:       gr,
		termW:        termW,
		termH:        termH,
		desiredLines: desired,
		rightMargin:  rightMargin,
		configPath:   configPath,
		saveConfig:   lib.SaveConfig,
	}
}

func (a *app) currentLayout() viewportLayout {
	return computeLayout(a.termW, a.termH, a.desiredLines, a.rightMargin, a.showBorder)
}

func (a *app) currentVisibleLines() int {
	return a.currentLayout().visibleLines
}

func (a *app) applyLayout() {
	layout := a.currentLayout()
	a.reader.SetWidth(layout.contentWidth)

	if a.bossMode {
		bossW := a.termW
		if bossW < 1 {
			bossW = 1
		}
		a.view.Border = false
		a.view.SetRect(0, 0, bossW, 1)
		a.view.Lines = []string{fakeShell}
		return
	}

	a.view.Border = layout.borderActive
	a.view.SetRect(0, 0, layout.boxW, layout.boxH)

	switch {
	case a.showHelp:
		a.view.Lines = reader.WrapLine(menuText, layout.contentWidth)
	case a.showProgress:
		a.view.Lines = reader.WrapLine(a.reader.GetProgress(), layout.contentWidth)
	case a.rowNumber != "":
		a.view.Lines = []string{a.rowNumber}
	case a.atEOFNotice:
		a.view.Lines = []string{"END"}
	default:
		a.view.Lines = a.reader.VisibleLines(layout.visibleLines)
	}
}

func (a *app) adjustRightMargin(delta int) {
	layout := a.currentLayout()
	next := layout.effectiveRightMargin + delta
	if next < 0 {
		next = 0
	}
	if next > layout.maxRightMargin {
		next = layout.maxRightMargin
	}

	if next != a.rightMargin {
		a.rightMargin = next
		if a.saveConfig != nil && a.configPath != "" {
			if err := a.saveConfig(a.configPath, lib.Config{RightMargin: a.rightMargin}); err != nil {
				log.Printf("Failed to save config: %v", err)
			}
		}
	}

	a.clearOverlays()
	a.pendingG = false
	a.atEOFNotice = false
	a.applyLayout()
}

func (a *app) startTimer() {
	if a.ticker != nil {
		return
	}
	a.ticker = time.NewTicker(interval * time.Millisecond)
	a.timerOn = true
}

func (a *app) stopTimer() {
	if a.ticker != nil {
		a.ticker.Stop()
		a.ticker = nil
	}
	a.timerOn = false
}

func (a *app) render() {
	ui.Clear()
	ui.Render(a.view)
}

// Init initializes the terminal UI and runs the event loop.
func Init(gr reader.Reader, opts Options) {
	var cfg lib.Config
	configPath, err := lib.DefaultConfigPath()
	if err == nil {
		if loaded, loadErr := lib.LoadConfig(configPath); loadErr == nil {
			cfg = loaded
		} else {
			log.Printf("Failed to load config: %v", loadErr)
		}
	}

	if err := ui.Init(); err != nil {
		log.Fatalf("failed to initialize the termui: %v", err)
	}
	defer ui.Close()

	termW, termH := ui.TerminalDimensions()
	a := newApp(gr, opts, termW, termH, cfg.RightMargin, configPath)
	a.applyLayout()
	a.render()
	a.runLoop()
}

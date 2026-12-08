package core

import (
	"log"
	"time"

	"github.com/TimothyYe/glance/lib"
	ui "github.com/gizak/termui/v3"
)

func (a *app) runLoop() {
	uiEvents := ui.PollEvents()
	defer a.stopTimer()

	for {
		var tickC <-chan time.Time
		if a.ticker != nil {
			tickC = a.ticker.C
		}

		select {
		case e := <-uiEvents:
			if a.handleEvent(e) {
				return
			}
			a.render()
		case <-tickC:
			a.handleTick()
			a.render()
		}
	}
}

func (a *app) handleTick() {
	if a.bossMode {
		return
	}
	a.clearOverlays()
	a.rowNumber = ""
	a.pendingG = false
	if a.reader.Next() == "END" {
		a.atEOFNotice = true
	} else {
		a.atEOFNotice = false
	}
	a.applyLayout()
}

func (a *app) clearOverlays() {
	a.showHelp = false
	a.showProgress = false
}

func (a *app) moveBy(delta int) {
	if delta == 1 {
		if a.reader.Next() == "END" {
			a.atEOFNotice = true
		} else {
			a.atEOFNotice = false
		}
		return
	}
	a.reader.Move(delta)
	a.atEOFNotice = false
}

func (a *app) toggleBossMode() {
	a.bossMode = !a.bossMode
	if a.bossMode {
		if a.timerOn {
			a.stopTimer()
			a.timerPausedByBoss = true
		}
		a.clearOverlays()
		a.rowNumber = ""
		a.pendingG = false
		a.atEOFNotice = false
	} else if a.timerPausedByBoss {
		a.timerPausedByBoss = false
		a.startTimer()
	}
	a.applyLayout()
}

func (a *app) handleEvent(e ui.Event) bool {
	if e.Type == ui.ResizeEvent {
		if payload, ok := e.Payload.(ui.Resize); ok {
			a.termW = payload.Width
			a.termH = payload.Height
			a.applyLayout()
		}
		return false
	}

	switch e.ID {
	case "q", "<C-c>":
		a.stopTimer()
		if err := a.reader.SaveProgress(); err != nil {
			log.Printf("Failed to save progress: %v", err)
		}
		return true
	case "b":
		a.toggleBossMode()
		return false
	}

	if a.bossMode {
		return false
	}

	switch e.ID {
	case "?":
		a.pendingG = false
		a.rowNumber = ""
		a.atEOFNotice = false
		a.showProgress = false
		a.showHelp = !a.showHelp
		a.applyLayout()
	case "p":
		a.pendingG = false
		a.rowNumber = ""
		a.atEOFNotice = false
		a.showHelp = false
		a.showProgress = !a.showProgress
		a.applyLayout()
	case "f":
		a.pendingG = false
		a.showBorder = !a.showBorder
		a.applyLayout()
	case "c":
		a.pendingG = false
		a.colorIndex = (a.colorIndex + 1) % len(colorPalette)
		a.view.TextStyle.Fg = colorPalette[a.colorIndex]
	case "t":
		a.pendingG = false
		if a.timerOn {
			a.stopTimer()
		} else {
			a.startTimer()
		}
	case "+", "=":
		a.adjustRightMargin(-marginStep)
	case "-", "_":
		a.adjustRightMargin(marginStep)
	case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
		a.clearOverlays()
		a.pendingG = false
		a.atEOFNotice = false
		if len(a.rowNumber) < maxRowNumDigits {
			a.rowNumber += e.ID
		}
		a.applyLayout()
	case "g":
		a.clearOverlays()
		a.atEOFNotice = false
		a.rowNumber = ""
		if a.pendingG {
			a.pendingG = false
			a.reader.First()
		} else {
			a.pendingG = true
		}
		a.applyLayout()
	case "G":
		a.clearOverlays()
		a.pendingG = false
		a.atEOFNotice = false
		if a.rowNumber == "" {
			a.reader.Last()
		} else {
			if num, err := lib.ParseRowNum(a.rowNumber); err == nil {
				target := num - 1
				if target < 0 {
					target = 0
				}
				a.reader.Goto(target)
			}
			a.rowNumber = ""
		}
		a.applyLayout()
	case "j", "<Down>", "<C-n>", "<Enter>":
		a.clearOverlays()
		a.pendingG = false
		if a.rowNumber == "" {
			a.moveBy(1)
		} else {
			if num, err := lib.ParseRowNum(a.rowNumber); err == nil {
				a.moveBy(num)
			}
			a.rowNumber = ""
		}
		a.applyLayout()
	case "k", "<Up>", "<C-p>":
		a.clearOverlays()
		a.pendingG = false
		if a.rowNumber == "" {
			a.moveBy(-1)
		} else {
			if num, err := lib.ParseRowNum(a.rowNumber); err == nil {
				a.moveBy(-num)
			}
			a.rowNumber = ""
		}
		a.applyLayout()
	case "<Space>", "<PageDown>", "<C-f>":
		a.clearOverlays()
		a.pendingG = false
		a.rowNumber = ""
		a.moveBy(a.currentVisibleLines())
		a.applyLayout()
	case "<PageUp>", "<C-b>":
		a.clearOverlays()
		a.pendingG = false
		a.rowNumber = ""
		a.moveBy(-a.currentVisibleLines())
		a.applyLayout()
	default:
		a.pendingG = false
	}

	return false
}

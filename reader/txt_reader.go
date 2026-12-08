package reader

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/mattn/go-runewidth"
)

const (
	defaultLineWidth = 80
	tabSpaces        = "    "
	progressV2Prefix = "v2:"
)

type readingAnchor struct {
	paragraph  int
	runeOffset int
}

type displayLine struct {
	text      string
	paragraph int
	startRune int
	endRune   int
}

// TxtReader loads plain text files, wraps paragraphs dynamically by terminal
// display width, and persists reading progress using width-independent anchors.
type TxtReader struct {
	paragraphs []string
	lines      []displayLine
	pos        int
	width      int
	anchor     readingAnchor
	filePath   string
	encoding   string
}

// NewTxtReader creates a TxtReader with automatic text encoding detection.
func NewTxtReader() *TxtReader {
	return &TxtReader{encoding: "auto"}
}

// NewTxtReaderWithEncoding creates a TxtReader configured with a specific encoding name.
func NewTxtReaderWithEncoding(encoding string) *TxtReader {
	if strings.TrimSpace(encoding) == "" {
		encoding = "auto"
	}
	return &TxtReader{encoding: encoding}
}

// WrapLine wraps a single line to at most maxWidth terminal display columns,
// breaking on spaces when possible without splitting UTF-8 runes.
func WrapLine(line string, maxWidth int) []string {
	dl := foldParagraph(0, line, maxWidth)
	if len(dl) == 0 {
		return nil
	}
	out := make([]string, len(dl))
	for i, item := range dl {
		out[i] = item.text
	}
	return out
}

func foldLine(line string, maxWidth int) []string {
	return WrapLine(line, maxWidth)
}

func foldParagraph(paragraphIdx int, line string, maxWidth int) []displayLine {
	if strings.TrimSpace(line) == "" {
		return nil
	}
	runes := []rune(line)
	if maxWidth <= 0 {
		return []displayLine{{
			text:      line,
			paragraph: paragraphIdx,
			startRune: 0,
			endRune:   len(runes),
		}}
	}

	var out []displayLine
	start := 0
	width := 0
	lastSpace := -1

	for i := 0; i < len(runes); i++ {
		w := runewidth.RuneWidth(runes[i])
		if width > 0 && width+w > maxWidth {
			if lastSpace > start && strings.TrimSpace(string(runes[start:lastSpace+1])) != "" {
				out = append(out, displayLine{
					text:      string(runes[start : lastSpace+1]),
					paragraph: paragraphIdx,
					startRune: start,
					endRune:   lastSpace + 1,
				})
				start = lastSpace + 1
				i = start - 1
				width = 0
				lastSpace = -1
			} else {
				if chunk := string(runes[start:i]); strings.TrimSpace(chunk) != "" {
					out = append(out, displayLine{
						text:      chunk,
						paragraph: paragraphIdx,
						startRune: start,
						endRune:   i,
					})
				}
				start = i
				width = w
				lastSpace = -1
				if runes[i] == ' ' {
					lastSpace = i
				}
			}
			continue
		}

		width += w
		if runes[i] == ' ' {
			lastSpace = i
		}
	}

	if start < len(runes) {
		if chunk := string(runes[start:]); strings.TrimSpace(chunk) != "" {
			out = append(out, displayLine{
				text:      chunk,
				paragraph: paragraphIdx,
				startRune: start,
				endRune:   len(runes),
			})
		}
	}

	return out
}

// Load reads, decodes, normalizes, and prepares a text file for reading.
func (txt *TxtReader) Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	decoded, err := DecodeText(data, txt.encoding)
	if err != nil {
		return err
	}

	rawLines := strings.Split(decoded, "\n")
	paragraphs := make([]string, 0, len(rawLines))
	for _, raw := range rawLines {
		cleaned := strings.ReplaceAll(strings.TrimSuffix(raw, "\r"), "\t", tabSpaces)
		if strings.TrimSpace(cleaned) == "" {
			continue
		}
		paragraphs = append(paragraphs, cleaned)
	}

	if len(paragraphs) == 0 {
		return errors.New("file contains no readable text")
	}

	txt.filePath = path
	txt.paragraphs = paragraphs
	txt.pos = 0
	txt.anchor = readingAnchor{paragraph: 0, runeOffset: 0}
	txt.rewrap(defaultLineWidth)
	txt.loadProgress()
	return nil
}

// SetWidth re-wraps all paragraphs for the given display width while keeping
// the current Reading Anchor stable across repeated resizes.
func (txt *TxtReader) SetWidth(width int) {
	if width < 1 {
		width = 1
	}
	if width == txt.width && len(txt.lines) > 0 {
		return
	}
	txt.rewrap(width)
}

func (txt *TxtReader) rewrap(width int) {
	txt.width = width
	if len(txt.paragraphs) == 0 {
		txt.lines = nil
		txt.pos = 0
		return
	}

	lines := make([]displayLine, 0, len(txt.paragraphs))
	for idx, p := range txt.paragraphs {
		lines = append(lines, foldParagraph(idx, p, width)...)
	}
	txt.lines = lines
	if len(txt.lines) == 0 {
		txt.pos = 0
		return
	}
	txt.pos = txt.resolveAnchor(txt.anchor)
}

func (txt *TxtReader) resolveAnchor(anchor readingAnchor) int {
	if len(txt.lines) == 0 {
		return 0
	}

	idx := sort.Search(len(txt.lines), func(i int) bool {
		l := txt.lines[i]
		return l.paragraph > anchor.paragraph ||
			(l.paragraph == anchor.paragraph && l.endRune > anchor.runeOffset)
	})

	if idx == len(txt.lines) {
		return len(txt.lines) - 1
	}
	if txt.lines[idx].paragraph != anchor.paragraph && idx > 0 && txt.lines[idx-1].paragraph == anchor.paragraph {
		return idx - 1
	}
	if idx < 0 {
		return 0
	}
	return idx
}

func (txt *TxtReader) setPos(pos int) {
	if len(txt.lines) == 0 {
		txt.pos = 0
		return
	}
	if pos < 0 {
		pos = 0
	}
	if pos > len(txt.lines)-1 {
		pos = len(txt.lines) - 1
	}
	txt.pos = pos
	cur := txt.lines[pos]
	txt.anchor = readingAnchor{
		paragraph:  cur.paragraph,
		runeOffset: cur.startRune,
	}
}

func canonicalPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	return abs
}

func progressFileForKey(key string) string {
	hash := md5.Sum([]byte(key))
	hashStr := hex.EncodeToString(hash[:])
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".glance", hashStr+".progress")
}

// SaveProgress writes the current Reading Anchor to the user's progress store.
func (txt *TxtReader) SaveProgress() error {
	progressFile := progressFileForKey(canonicalPath(txt.filePath))
	dir := filepath.Dir(progressFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	payload := fmt.Sprintf("%s%d:%d", progressV2Prefix, txt.anchor.paragraph, txt.anchor.runeOffset)
	return os.WriteFile(progressFile, []byte(payload), 0644)
}

func (txt *TxtReader) loadProgress() {
	canonical := canonicalPath(txt.filePath)
	data, err := os.ReadFile(progressFileForKey(canonical))
	if err != nil && canonical != txt.filePath {
		data, err = os.ReadFile(progressFileForKey(txt.filePath))
	}
	if err != nil {
		return
	}

	raw := strings.TrimSpace(string(data))
	if strings.HasPrefix(raw, progressV2Prefix) {
		parts := strings.Split(strings.TrimPrefix(raw, progressV2Prefix), ":")
		if len(parts) != 2 {
			return
		}
		paragraph, err1 := strconv.Atoi(parts[0])
		runeOffset, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil || len(txt.paragraphs) == 0 {
			return
		}
		if paragraph < 0 {
			paragraph = 0
		}
		if paragraph >= len(txt.paragraphs) {
			paragraph = len(txt.paragraphs) - 1
		}
		if runeOffset < 0 {
			runeOffset = 0
		}
		txt.anchor = readingAnchor{paragraph: paragraph, runeOffset: runeOffset}
		txt.pos = txt.resolveAnchor(txt.anchor)
		return
	}

	pos, err := strconv.Atoi(raw)
	if err != nil {
		return
	}
	if pos >= 0 && pos < len(txt.lines) {
		txt.setPos(pos)
	}
}

// Current returns the currently selected display line.
func (txt *TxtReader) Current() string {
	if len(txt.lines) == 0 {
		return ""
	}
	return txt.lines[txt.pos].text
}

// VisibleLines returns up to count consecutive display lines starting at the current position.
func (txt *TxtReader) VisibleLines(count int) []string {
	if len(txt.lines) == 0 {
		return nil
	}
	if count < 1 {
		count = 1
	}
	end := txt.pos + count
	if end > len(txt.lines) {
		end = len(txt.lines)
	}
	out := make([]string, end-txt.pos)
	for i := txt.pos; i < end; i++ {
		out[i-txt.pos] = txt.lines[i].text
	}
	return out
}

// Next advances by one display line, returning "END" if already at the last line.
func (txt *TxtReader) Next() string {
	if len(txt.lines) == 0 {
		return ""
	}
	if txt.pos+1 >= len(txt.lines) {
		txt.setPos(len(txt.lines) - 1)
		return "END"
	}
	txt.setPos(txt.pos + 1)
	return txt.Current()
}

// Prev moves back by one display line.
func (txt *TxtReader) Prev() string {
	if len(txt.lines) == 0 {
		return ""
	}
	txt.setPos(txt.pos - 1)
	return txt.Current()
}

// Move shifts the current display line by delta lines, clamping at both ends.
func (txt *TxtReader) Move(delta int) string {
	if len(txt.lines) == 0 {
		return ""
	}
	txt.setPos(txt.pos + delta)
	return txt.Current()
}

// First jumps to the first display line.
func (txt *TxtReader) First() string {
	if len(txt.lines) == 0 {
		return ""
	}
	txt.setPos(0)
	return txt.Current()
}

// Last jumps to the last display line.
func (txt *TxtReader) Last() string {
	if len(txt.lines) == 0 {
		return ""
	}
	txt.setPos(len(txt.lines) - 1)
	return txt.Current()
}

// CurrentPos returns the zero-based index of the current display line.
func (txt *TxtReader) CurrentPos() int {
	return txt.pos
}

// TotalLines returns the total number of display lines at the current width.
func (txt *TxtReader) TotalLines() int {
	return len(txt.lines)
}

// Goto jumps to the zero-based display line pos, clamped within bounds.
func (txt *TxtReader) Goto(pos int) string {
	if len(txt.lines) == 0 {
		return ""
	}
	txt.setPos(pos)
	return txt.Current()
}

// GetProgress formats the current reading percentage and line position.
func (txt *TxtReader) GetProgress() string {
	if len(txt.lines) == 0 {
		return "(0 / 0)"
	}
	pct := float64(txt.pos+1) * 100 / float64(len(txt.lines))
	return fmt.Sprintf("%.1f%% (%d / %d)", pct, txt.pos+1, len(txt.lines))
}

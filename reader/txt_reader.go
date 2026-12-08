package reader

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mattn/go-runewidth"
)

const maxLineWidth = 80

type TxtReader struct {
	content  []string
	pos      int
	filePath string
}

func NewTxtReader() *TxtReader {
	return &TxtReader{}
}

// foldLine wraps a single line to at most maxWidth terminal display columns,
// breaking on spaces when possible to match `fold -s` without splitting UTF-8 runes.
func foldLine(line string, maxWidth int) []string {
	if strings.TrimSpace(line) == "" {
		return nil
	}
	if maxWidth <= 0 {
		return []string{line}
	}

	runes := []rune(line)
	var out []string
	start := 0
	width := 0
	lastSpace := -1

	for i := 0; i < len(runes); i++ {
		w := runewidth.RuneWidth(runes[i])
		if width > 0 && width+w > maxWidth {
			if lastSpace > start && strings.TrimSpace(string(runes[start:lastSpace+1])) != "" {
				out = append(out, string(runes[start:lastSpace+1]))
				start = lastSpace + 1
				i = start - 1
				width = 0
				lastSpace = -1
			} else {
				if chunk := string(runes[start:i]); strings.TrimSpace(chunk) != "" {
					out = append(out, chunk)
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
			out = append(out, chunk)
		}
	}

	return out
}

func (txt *TxtReader) Load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	txt.filePath = path
	txt.content = nil

	br := bufio.NewReader(file)
	for {
		line, readErr := br.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return readErr
		}

		cleaned := strings.ReplaceAll(strings.TrimSuffix(line, "\n"), "\r", "")
		txt.content = append(txt.content, foldLine(cleaned, maxLineWidth)...)

		if errors.Is(readErr, io.EOF) {
			break
		}
	}

	txt.pos = 0
	txt.loadProgress()
	return nil
}

func (txt *TxtReader) getProgressFile() string {
	hash := md5.Sum([]byte(txt.filePath))
	hashStr := hex.EncodeToString(hash[:])
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".glance", hashStr+".progress")
}

func (txt *TxtReader) SaveProgress() error {
	progressFile := txt.getProgressFile()
	dir := filepath.Dir(progressFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(progressFile, []byte(strconv.Itoa(txt.pos)), 0644)
}

func (txt *TxtReader) loadProgress() {
	progressFile := txt.getProgressFile()
	data, err := os.ReadFile(progressFile)
	if err != nil {
		return
	}
	pos, err := strconv.Atoi(string(data))
	if err != nil {
		return
	}
	if pos >= 0 && pos < len(txt.content) {
		txt.pos = pos
	}
}

func (txt *TxtReader) Current() string {
	return txt.content[txt.pos]
}

func (txt *TxtReader) Next() string {
	txt.pos++

	if txt.pos <= len(txt.content)-1 {
		return txt.content[txt.pos]
	}
	txt.pos = len(txt.content) - 1

	return "END"
}

func (txt *TxtReader) Prev() string {
	txt.pos--

	if txt.pos < 0 {
		txt.pos = 0
	}

	return txt.content[txt.pos]
}

func (txt *TxtReader) First() string {
	txt.pos = 0
	return txt.content[0]
}

func (txt *TxtReader) Last() string {
	txt.pos = len(txt.content) - 1
	return txt.content[len(txt.content)-1]
}

func (txt *TxtReader) CurrentPos() int {
	return txt.pos
}

func (txt *TxtReader) Goto(pos int) string {
	if pos < 0 {
		pos = 0
	}

	if pos > len(txt.content)-1 {
		pos = len(txt.content) - 1
	}

	txt.pos = pos
	return txt.content[txt.pos]
}

func (txt *TxtReader) GetProgress() string {
	return fmt.Sprintf("(%d / %d)", txt.pos+1, len(txt.content))
}

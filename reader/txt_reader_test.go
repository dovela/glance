package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

func TestFoldLineChineseUTF8(t *testing.T) {
	line := "这是魂天帝因其“时间逆流”能力，再度回到千年前的斗气大陆后，在萧家开启的一段故事。唐海媚，乌坦城萧家萧战之妻，萧鼎、萧厉、萧炎之母。"
	chunks := foldLine(line, maxLineWidth)
	if len(chunks) < 2 {
		t.Fatalf("expected long Chinese line to wrap into multiple chunks, got %d", len(chunks))
	}

	for i, chunk := range chunks {
		if !utf8.ValidString(chunk) {
			t.Fatalf("chunk %d is not valid UTF-8: %q", i, chunk)
		}
		if strings.ContainsRune(chunk, '\ufffd') {
			t.Fatalf("chunk %d contains replacement character: %q", i, chunk)
		}
		if w := runewidth.StringWidth(chunk); w > maxLineWidth {
			t.Fatalf("chunk %d exceeds maxLineWidth (%d > %d): %q", i, w, maxLineWidth, chunk)
		}
	}

	if got := strings.Join(chunks, ""); got != line {
		t.Fatalf("joined chunks mismatch:\ngot:  %q\nwant: %q", got, line)
	}
}

func TestFoldLineMixedAndEnglishWordWrap(t *testing.T) {
	// Break on spaces between English words when possible.
	english := strings.Repeat("word ", 20)
	chunks := foldLine(english, maxLineWidth)
	if len(chunks) < 2 {
		t.Fatalf("expected English line to wrap, got %d chunks", len(chunks))
	}
	for i, chunk := range chunks {
		if w := runewidth.StringWidth(chunk); w > maxLineWidth {
			t.Fatalf("English chunk %d exceeds maxLineWidth (%d > %d): %q", i, w, maxLineWidth, chunk)
		}
	}
	if got := strings.Join(chunks, ""); got != english {
		t.Fatalf("joined English chunks mismatch:\ngot:  %q\nwant: %q", got, english)
	}

	// Hard-wrap a single token wider than maxLineWidth.
	longToken := strings.Repeat("a", 95)
	tokenChunks := foldLine(longToken, maxLineWidth)
	if len(tokenChunks) != 2 {
		t.Fatalf("expected 2 chunks for 95-char token, got %d", len(tokenChunks))
	}
	if len(tokenChunks[0]) != maxLineWidth || len(tokenChunks[1]) != 15 {
		t.Fatalf("unexpected chunk lengths: %d, %d", len(tokenChunks[0]), len(tokenChunks[1]))
	}

	// Mixed Chinese, English, and punctuation.
	mixed := "Hello 世界！This is a mixed-width paragraph with 中文标点符号：，。“”以及 English words 1234567890."
	mixedChunks := foldLine(mixed, maxLineWidth)
	for i, chunk := range mixedChunks {
		if !utf8.ValidString(chunk) || strings.ContainsRune(chunk, '\ufffd') {
			t.Fatalf("mixed chunk %d invalid UTF-8: %q", i, chunk)
		}
		if w := runewidth.StringWidth(chunk); w > maxLineWidth {
			t.Fatalf("mixed chunk %d exceeds maxLineWidth (%d > %d): %q", i, w, maxLineWidth, chunk)
		}
	}
	if got := strings.Join(mixedChunks, ""); got != mixed {
		t.Fatalf("joined mixed chunks mismatch:\ngot:  %q\nwant: %q", got, mixed)
	}
}

func TestFoldLineLeadingSpaces(t *testing.T) {
	cases := []string{
		"    " + strings.Repeat("字", 45),
		"    " + strings.Repeat("x", 90),
	}
	for _, tc := range cases {
		chunks := foldLine(tc, maxLineWidth)
		if len(chunks) < 2 {
			t.Fatalf("expected %q to wrap into >=2 chunks, got %d", tc, len(chunks))
		}
		for i, chunk := range chunks {
			if w := runewidth.StringWidth(chunk); w > maxLineWidth {
				t.Fatalf("chunk %d exceeds maxLineWidth (%d > %d): %q", i, w, maxLineWidth, chunk)
			}
		}
		if got := strings.Join(chunks, ""); got != tc {
			t.Fatalf("joined chunks mismatch:\ngot:  %q\nwant: %q", got, tc)
		}
	}
}

func TestTxtReaderLoadCRLFBlankAndNoTrailingNewline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "novel.txt")
	longCN := "在这座城中，有一名普通的年轻美妇，她的名字叫唐海媚，是极为普通的姓名。相貌虽说不上是美若天仙，却也称得上是清秀可人。"
	content := "\r\n   \r\n" + longCN + "\r\n\t\r\n最后一行没有换行符"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	tr := NewTxtReader()
	if err := tr.Load(path); err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}

	if len(tr.content) < 3 {
		t.Fatalf("expected at least 3 folded lines, got %d: %#v", len(tr.content), tr.content)
	}
	if got := tr.Last(); got != "最后一行没有换行符" {
		t.Fatalf("expected last line without trailing newline to be preserved, got %q", got)
	}
	for i, line := range tr.content {
		if strings.ContainsRune(line, '\r') {
			t.Fatalf("line %d still contains CR: %q", i, line)
		}
		if !utf8.ValidString(line) || strings.ContainsRune(line, '\ufffd') {
			t.Fatalf("line %d has invalid UTF-8: %q", i, line)
		}
		if w := runewidth.StringWidth(line); w > maxLineWidth {
			t.Fatalf("line %d exceeds maxLineWidth (%d > %d): %q", i, w, maxLineWidth, line)
		}
	}
}

func TestTxtReaderLoadMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.txt")
	tr := NewTxtReader()
	if err := tr.Load(missing); err == nil {
		t.Fatal("expected error when loading missing file, got nil")
	}
}

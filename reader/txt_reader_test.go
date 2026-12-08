package reader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/unicode"
)

func TestFoldLineChineseUTF8(t *testing.T) {
	line := "这是魂天帝因其“时间逆流”能力，再度回到千年前的斗气大陆后，在萧家开启的一段故事。唐海媚，乌坦城萧家萧战之妻，萧鼎、萧厉、萧炎之母。"
	chunks := foldLine(line, defaultLineWidth)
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
		if w := runewidth.StringWidth(chunk); w > defaultLineWidth {
			t.Fatalf("chunk %d exceeds defaultLineWidth (%d > %d): %q", i, w, defaultLineWidth, chunk)
		}
	}

	if got := strings.Join(chunks, ""); got != line {
		t.Fatalf("joined chunks mismatch:\ngot:  %q\nwant: %q", got, line)
	}
}

func TestFoldLineMixedAndEnglishWordWrap(t *testing.T) {
	english := strings.Repeat("word ", 20)
	chunks := foldLine(english, defaultLineWidth)
	if len(chunks) < 2 {
		t.Fatalf("expected English line to wrap, got %d chunks", len(chunks))
	}
	for i, chunk := range chunks {
		if w := runewidth.StringWidth(chunk); w > defaultLineWidth {
			t.Fatalf("English chunk %d exceeds defaultLineWidth (%d > %d): %q", i, w, defaultLineWidth, chunk)
		}
	}
	if got := strings.Join(chunks, ""); got != english {
		t.Fatalf("joined English chunks mismatch:\ngot:  %q\nwant: %q", got, english)
	}

	longToken := strings.Repeat("a", 95)
	tokenChunks := foldLine(longToken, defaultLineWidth)
	if len(tokenChunks) != 2 {
		t.Fatalf("expected 2 chunks for 95-char token, got %d", len(tokenChunks))
	}
	if len(tokenChunks[0]) != defaultLineWidth || len(tokenChunks[1]) != 15 {
		t.Fatalf("unexpected chunk lengths: %d, %d", len(tokenChunks[0]), len(tokenChunks[1]))
	}

	mixed := "Hello 世界！This is a mixed-width paragraph with 中文标点符号：，。“”以及 English words 1234567890."
	mixedChunks := foldLine(mixed, defaultLineWidth)
	for i, chunk := range mixedChunks {
		if !utf8.ValidString(chunk) || strings.ContainsRune(chunk, '\ufffd') {
			t.Fatalf("mixed chunk %d invalid UTF-8: %q", i, chunk)
		}
		if w := runewidth.StringWidth(chunk); w > defaultLineWidth {
			t.Fatalf("mixed chunk %d exceeds defaultLineWidth (%d > %d): %q", i, w, defaultLineWidth, chunk)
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
		chunks := foldLine(tc, defaultLineWidth)
		if len(chunks) < 2 {
			t.Fatalf("expected %q to wrap into >=2 chunks, got %d", tc, len(chunks))
		}
		for i, chunk := range chunks {
			if w := runewidth.StringWidth(chunk); w > defaultLineWidth {
				t.Fatalf("chunk %d exceeds defaultLineWidth (%d > %d): %q", i, w, defaultLineWidth, chunk)
			}
		}
		if got := strings.Join(chunks, ""); got != tc {
			t.Fatalf("joined chunks mismatch:\ngot:  %q\nwant: %q", got, tc)
		}
	}
}

func TestTxtReaderLoadCRLFBlankTabAndNoTrailingNewline(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "novel.txt")
	longCN := "在这座城中，有一名普通的年轻美妇，她的名字叫唐海媚，是极为普通的姓名。相貌虽说不上是美若天仙，却也称得上是清秀可人。"
	content := "\r\n   \r\n\t" + longCN + "\r\n\t\r\n最后一行没有换行符"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	tr := NewTxtReader()
	if err := tr.Load(path); err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}

	if tr.TotalLines() < 3 {
		t.Fatalf("expected at least 3 folded lines, got %d", tr.TotalLines())
	}
	if got := tr.First(); !strings.HasPrefix(got, "    在这座城中") {
		t.Fatalf("expected tab to expand to 4 spaces, got %q", got)
	}
	if got := tr.Last(); got != "最后一行没有换行符" {
		t.Fatalf("expected last line without trailing newline to be preserved, got %q", got)
	}
	for i, line := range tr.VisibleLines(tr.TotalLines()) {
		if strings.ContainsRune(line, '\r') || strings.ContainsRune(line, '\t') {
			t.Fatalf("line %d still contains CR or tab: %q", i, line)
		}
		if !utf8.ValidString(line) || strings.ContainsRune(line, '\ufffd') {
			t.Fatalf("line %d has invalid UTF-8: %q", i, line)
		}
		if w := runewidth.StringWidth(line); w > defaultLineWidth {
			t.Fatalf("line %d exceeds defaultLineWidth (%d > %d): %q", i, w, defaultLineWidth, line)
		}
	}
}

func TestTxtReaderLoadEmptyAndMissingFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	missing := filepath.Join(t.TempDir(), "missing.txt")
	tr := NewTxtReader()
	if err := tr.Load(missing); err == nil {
		t.Fatal("expected error when loading missing file, got nil")
	}

	for name, body := range map[string]string{
		"empty":      "",
		"whitespace": "  \r\n\t\n   ",
	} {
		p := filepath.Join(t.TempDir(), name+".txt")
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatalf("failed to write %s file: %v", name, err)
		}
		if err := NewTxtReader().Load(p); err == nil {
			t.Fatalf("expected error for %s file, got nil", name)
		}
	}
}

func TestDecodeTextEncodings(t *testing.T) {
	sample := "第一章 萧炎\n你好，世界！"

	gbkBytes, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte(sample))
	if err != nil {
		t.Fatalf("GBK encode failed: %v", err)
	}
	gb18030Bytes, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("𠮷𪚥测试"))
	if err != nil {
		t.Fatalf("GB18030 encode failed: %v", err)
	}
	utf16LEBytes, err := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewEncoder().Bytes([]byte(sample))
	if err != nil {
		t.Fatalf("UTF-16LE encode failed: %v", err)
	}
	utf16BEBytes, err := unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewEncoder().Bytes([]byte(sample))
	if err != nil {
		t.Fatalf("UTF-16BE encode failed: %v", err)
	}
	utf8BOMBytes := append([]byte{0xEF, 0xBB, 0xBF}, []byte(sample)...)

	cases := []struct {
		name string
		data []byte
		enc  string
		want string
	}{
		{name: "auto UTF-8 BOM", data: utf8BOMBytes, enc: "auto", want: sample},
		{name: "auto UTF-16LE BOM", data: utf16LEBytes, enc: "auto", want: sample},
		{name: "auto UTF-16BE BOM", data: utf16BEBytes, enc: "auto", want: sample},
		{name: "auto GBK", data: gbkBytes, enc: "auto", want: sample},
		{name: "auto GB18030", data: gb18030Bytes, enc: "auto", want: "𠮷𪚥测试"},
		{name: "explicit GBK", data: gbkBytes, enc: "gbk", want: sample},
		{name: "explicit UTF-16", data: utf16BEBytes, enc: "utf-16", want: sample},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeText(tc.data, tc.enc)
			if err != nil {
				t.Fatalf("DecodeText failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("decoded mismatch: got %q, want %q", got, tc.want)
			}
		})
	}

	if _, err := DecodeText([]byte("abc"), "unknown-charset"); err == nil {
		t.Fatal("expected error for unsupported encoding, got nil")
	}
}

func TestTxtReaderSetWidthAndReadingAnchorStability(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "book.txt")
	p0 := "第一段内容用来测试前导定位是否准确。"
	p1 := "第二段是一段比较长的中文文本，用于验证在不同终端宽度之间反复切换时阅读锚点是否保持稳定而不发生漂移。"
	p2 := "第三段结尾。"
	if err := os.WriteFile(path, []byte(strings.Join([]string{p0, p1, p2}, "\n")), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	tr := NewTxtReader()
	if err := tr.Load(path); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	tr.SetWidth(20)
	// Navigate to the middle of p1.
	targetIdx := -1
	all := tr.VisibleLines(tr.TotalLines())
	for i, line := range all {
		if strings.Contains(line, "不同终端宽度") {
			targetIdx = i
			break
		}
	}
	if targetIdx < 0 {
		t.Fatalf("failed to find target phrase in wrapped lines: %#v", all)
	}
	tr.Goto(targetIdx)
	wantAnchor := tr.anchor

	for _, w := range []int{2, 10, 120, 80, 20} {
		tr.SetWidth(w)
		for _, line := range tr.VisibleLines(tr.TotalLines()) {
			if rw := runewidth.StringWidth(line); rw > w {
				t.Fatalf("at width %d, wrapped line %q has width %d", w, line, rw)
			}
		}
		if tr.anchor != wantAnchor {
			t.Fatalf("anchor mutated across resize to width %d: got %+v, want %+v", w, tr.anchor, wantAnchor)
		}
	}

	if got := tr.Current(); !strings.Contains(got, "不同终端宽度") && !strings.Contains(got, "反复切换") {
		t.Fatalf("expected restored line near original position, got %q", got)
	}
	if got := tr.CurrentPos(); got != targetIdx {
		t.Fatalf("expected roundtrip back to pos %d at width 20, got %d", targetIdx, got)
	}
}

func TestTxtReaderVisibleLinesAndGetProgress(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "lines.txt")
	if err := os.WriteFile(path, []byte("L1\nL2\nL3\nL4\n"), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	tr := NewTxtReader()
	if err := tr.Load(path); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	got := tr.VisibleLines(3)
	if len(got) != 3 || got[0] != "L1" || got[1] != "L2" || got[2] != "L3" {
		t.Fatalf("unexpected VisibleLines(3) at start: %#v", got)
	}

	tr.Goto(2)
	got = tr.VisibleLines(5)
	if len(got) != 2 || got[0] != "L3" || got[1] != "L4" {
		t.Fatalf("unexpected VisibleLines(5) near EOF: %#v", got)
	}

	if progress := tr.GetProgress(); progress != "75.0% (3 / 4)" {
		t.Fatalf("unexpected GetProgress output: %q", progress)
	}
}

func TestTxtReaderProgressV2LegacyAndCanonicalPath(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	bookPath := filepath.Join(dir, "story.txt")
	content := "第一段开头第一句。\n第二段有很多汉字可以用来测试按照锚点跨宽度恢复进度的准确性。\n第三段结束。\n"
	if err := os.WriteFile(bookPath, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	tr1 := NewTxtReader()
	if err := tr1.Load(bookPath); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	tr1.SetWidth(20)
	tr1.Goto(2) // Inside paragraph 1.
	wantLineAtWidth20 := tr1.Current()
	if err := tr1.SaveProgress(); err != nil {
		t.Fatalf("SaveProgress failed: %v", err)
	}

	// Reopen via a relative path from dir and verify canonical path matches.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd failed: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir failed: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	tr2 := NewTxtReader()
	if err := tr2.Load("story.txt"); err != nil {
		t.Fatalf("Load relative path failed: %v", err)
	}
	tr2.SetWidth(20)
	if got := tr2.Current(); got != wantLineAtWidth20 {
		t.Fatalf("expected restored line %q via canonical path, got %q", wantLineAtWidth20, got)
	}

	// Legacy plain integer progress file fallback on raw path.
	legacyBook := filepath.Join(dir, "legacy.txt")
	if err := os.WriteFile(legacyBook, []byte("A\nB\nC\n"), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	legacyProg := progressFileForKey(canonicalPath(legacyBook))
	if err := os.MkdirAll(filepath.Dir(legacyProg), 0755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	if err := os.WriteFile(legacyProg, []byte("2"), 0644); err != nil {
		t.Fatalf("WriteFile legacy progress failed: %v", err)
	}

	trLegacy := NewTxtReader()
	if err := trLegacy.Load(legacyBook); err != nil {
		t.Fatalf("Load legacy book failed: %v", err)
	}
	if got := trLegacy.Current(); got != "C" {
		t.Fatalf("expected legacy progress to restore line %q, got %q", "C", got)
	}
}

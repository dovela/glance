package main

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestCreateReaderLoadsTxtFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(path, []byte("hello\nworld\n"), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	r, err := createReader(path, "auto")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if r == nil {
		t.Fatal("expected a reader, got nil")
	}
	if got := r.Current(); got != "hello" {
		t.Fatalf("expected loaded content to start with %q, got %q", "hello", got)
	}
}

func TestCreateReaderAutoDetectsGBK(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	raw, err := simplifiedchinese.GBK.NewEncoder().Bytes([]byte("第一章 开始\n"))
	if err != nil {
		t.Fatalf("failed to encode GBK sample: %v", err)
	}

	path := filepath.Join(t.TempDir(), "gbk.txt")
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	r, err := createReader(path, "auto")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got := r.Current(); got != "第一章 开始" {
		t.Fatalf("expected decoded GBK line %q, got %q", "第一章 开始", got)
	}
}

func TestCreateReaderRejectsInvalidEncodingAndEmptyFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(path, []byte("hello\n"), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	if _, err := createReader(path, "latin99"); err == nil {
		t.Fatal("expected error for unsupported encoding, got nil")
	}

	emptyPath := filepath.Join(t.TempDir(), "empty.txt")
	if err := os.WriteFile(emptyPath, []byte("   \r\n\t\n"), 0644); err != nil {
		t.Fatalf("failed to write empty file: %v", err)
	}
	if _, err := createReader(emptyPath, "auto"); err == nil {
		t.Fatal("expected error for empty/whitespace file, got nil")
	}
}

func TestCreateReaderRejectsUnsupportedFormat(t *testing.T) {
	r, err := createReader("book.pdf", "auto")
	if err == nil {
		t.Fatal("expected an error for unsupported format, got nil")
	}
	if r != nil {
		t.Fatalf("expected nil reader on error, got %v", r)
	}
}

func TestResolveVersionFallsBackToDev(t *testing.T) {
	if got := resolveVersion(""); got != "dev" {
		t.Fatalf("expected %q for an empty injected version, got %q", "dev", got)
	}
}

func TestResolveVersionUsesInjectedValue(t *testing.T) {
	if got := resolveVersion("1.2.3"); got != "1.2.3" {
		t.Fatalf("expected the injected version %q, got %q", "1.2.3", got)
	}
}

func TestCreateReaderPropagatesLoadError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist.txt")

	r, err := createReader(missing, "auto")
	if err == nil {
		t.Fatal("expected an error for a missing file, got nil")
	}
	if r != nil {
		t.Fatalf("expected nil reader on error, got %v", r)
	}
}

func TestRootCmdRejectsInvalidLinesFlag(t *testing.T) {
	t.Cleanup(func() {
		lines = 1
		encoding = "auto"
		rootCmd.SetArgs(nil)
	})

	path := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(path, []byte("hello\n"), 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	rootCmd.SetArgs([]string{"--lines", "0", path})
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected error when --lines is 0, got nil")
	}
}

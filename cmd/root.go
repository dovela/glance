package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/TimothyYe/glance/core"
	"github.com/TimothyYe/glance/reader"
)

// Version is injected at build time via -ldflags "-X main.Version=...".
var Version string

var (
	lines    int
	encoding string
)

// resolveVersion returns the build-injected version, or "dev" when none was set.
func resolveVersion(version string) string {
	if version == "" {
		return "dev"
	}
	return version
}

func validateLines(n int) error {
	if n < 1 {
		return fmt.Errorf("lines must be at least 1")
	}
	return nil
}

var rootCmd = &cobra.Command{
	Use:          "glance <file>",
	Short:        "A cross-platform command-line text novel reader",
	Version:      resolveVersion(Version),
	Args:         cobra.MaximumNArgs(1),
	SilenceUsage: true,
	RunE:         run,
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.Flags().IntVarP(&lines, "lines", "n", 1, "number of lines to display at once")
	rootCmd.Flags().StringVar(&encoding, "encoding", "auto", "text encoding (auto, utf-8, gb18030, gbk, utf-16)")
}

func run(_ *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please input the filename")
	}
	if err := validateLines(lines); err != nil {
		return err
	}

	r, err := createReader(args[0], encoding)
	if err != nil {
		return err
	}

	core.Init(r, core.Options{Lines: lines})
	return nil
}

// createReader selects a reader based on the file extension and loads the file.
func createReader(path, textEncoding string) (reader.Reader, error) {
	ext := strings.ToUpper(filepath.Ext(path))

	switch ext {
	case ".TXT":
		r := reader.Reader(reader.NewTxtReaderWithEncoding(textEncoding))
		if err := r.Load(path); err != nil {
			return nil, err
		}
		return r, nil
	default:
		return nil, fmt.Errorf("unsupported file format")
	}
}

// Execute runs the root command, exiting non-zero on error.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

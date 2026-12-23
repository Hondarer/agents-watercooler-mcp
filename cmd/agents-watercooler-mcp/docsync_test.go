package main

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/agents-watercooler-mcp/internal/tools"
)

// reference.md is the source of the options of serve and of the tool list, in Japanese and in
// English. These tests compare its tables with the names that the code registers.

var (
	// The first cell of a row: `--name` in backticks, or a link whose text is the tool name.
	optionCell = regexp.MustCompile("`--([a-z][a-z0-9-]*)`")
	toolCell   = regexp.MustCompile("^\\[`?([a-z][a-z0-9]*_[a-z0-9_]+)`?\\]")
)

var references = []struct {
	file, optionsHeading, toolsHeading string
}{
	{"docs/ja/reference.md", "### オプション", "## ツール一覧"},
	{"docs/en/reference.md", "### Options", "## Tool List"},
}

// firstCells returns the first cell of every row of the first table below heading.
func firstCells(t *testing.T, file, heading string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(file)))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	i := slices.Index(lines, heading)
	if i < 0 {
		t.Fatalf("%s has no heading %q", file, heading)
	}
	var rows []string
	for _, line := range lines[i+1:] {
		switch {
		case strings.HasPrefix(line, "|"):
			rows = append(rows, strings.TrimSpace(strings.Split(line, "|")[1]))
		case len(rows) > 0 || strings.HasPrefix(line, "#"):
			if len(rows) < 3 {
				t.Fatalf("%s: no table below %q", file, heading)
			}
			return rows[2:] // without the header and the separator
		}
	}
	t.Fatalf("%s: no table below %q", file, heading)
	return nil
}

// namesInCells returns the names that re finds in the cells. A cell may hold several.
func namesInCells(t *testing.T, file string, cells []string, re *regexp.Regexp) []string {
	t.Helper()
	var names []string
	for _, c := range cells {
		found := re.FindAllStringSubmatch(c, -1)
		if len(found) == 0 {
			t.Errorf("%s: no name in the first cell %q", file, c)
		}
		for _, m := range found {
			names = append(names, m[1])
		}
	}
	return names
}

func compareNames(t *testing.T, file, what string, code, doc []string) {
	t.Helper()
	for _, name := range code {
		if !slices.Contains(doc, name) {
			t.Errorf("%s: the table lacks the %s %s", file, what, name)
		}
	}
	for i, name := range doc {
		if !slices.Contains(code, name) {
			t.Errorf("%s: the table has the %s %s, which the code does not have", file, what, name)
		}
		if slices.Contains(doc[:i], name) {
			t.Errorf("%s: the table has the %s %s twice", file, what, name)
		}
	}
}

func TestReferenceServeOptions(t *testing.T) {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if _, err := parseServeFlags(fs, nil); err != nil {
		t.Fatal(err)
	}
	var code []string
	fs.VisitAll(func(f *flag.Flag) { code = append(code, f.Name) })
	for _, r := range references {
		cells := firstCells(t, r.file, r.optionsHeading)
		compareNames(t, r.file, "option", code, namesInCells(t, r.file, cells, optionCell))
	}
}

func TestReferenceTools(t *testing.T) {
	var code []string
	for name := range tools.Catalog() {
		code = append(code, name)
	}
	slices.Sort(code)
	for _, r := range references {
		cells := firstCells(t, r.file, r.toolsHeading)
		compareNames(t, r.file, "tool", code, namesInCells(t, r.file, cells, toolCell))
	}
}

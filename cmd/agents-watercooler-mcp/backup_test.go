package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/agents-watercooler-mcp/internal/cmdline"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

func TestBackupCommand(t *testing.T) {
	dir := t.TempDir()
	src, out := filepath.Join(dir, "test.db"), filepath.Join(dir, "new file.db")
	var stdout, stderr bytes.Buffer
	const exitUsage = cmdline.ExitUsage
	run := func(want int, args ...string) {
		t.Helper()
		stdout.Reset()
		stderr.Reset()
		if got := rootGroup(t.Context(), nil).Run(append([]string{"backup"}, args...), &stdout, &stderr); got != want {
			t.Fatalf("%q: got %d, want %d: %s", args, got, want, &stderr)
		}
		if want != exitOK && (stdout.Len() != 0 || stderr.Len() == 0) {
			t.Fatalf("%q: stdout=%q stderr=%q", args, &stdout, &stderr)
		}
	}
	for _, arg := range []string{"--help", "-h"} {
		run(exitOK, arg)
		if !strings.Contains(stdout.String(), "backup --db FILE --out FILE") || stderr.Len() != 0 {
			t.Fatal("missing usage")
		}
	}
	run(exitUsage)
	run(exitUsage, "--unknown")
	run(exitUsage, "--db", src)
	run(exitUsage, "--out", out)
	run(exitUsage, "--db=", "--out", out)
	run(exitUsage, "--db", src, "--out=")
	run(exitUsage, "--db", src, "--out", out, "extra")
	run(exitUsage, "--db", src+"?x", "--out", out)
	run(exitFail, "--db", src, "--out", out)
	s, err := store.Open(t.Context(), src)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	run(exitOK, "--out", out, "--db", src)
	if !strings.Contains(stdout.String(), out) || stderr.Len() != 0 {
		t.Fatalf("stdout=%q stderr=%q", &stdout, &stderr)
	}
	run(exitFail, "--db", src, "--out", out)
}

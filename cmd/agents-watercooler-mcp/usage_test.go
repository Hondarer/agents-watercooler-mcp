package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := rootGroup(context.Background(), strings.NewReader("")).Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// Every command answers a request for help on standard output with exit code 0, and reports an
// unknown option on standard error with exit code 2.
func TestHelpAndUnknownOptions(t *testing.T) {
	commands := []string{"serve", "version", "export", "backup", "tools", "call",
		"user add", "user role", "user allow-from", "user list", "user rotate", "user expiry", "user remove",
		"session list", "session remove", "memory list", "memory remove", "message list", "message show",
		"connection add", "connection remove", "connection status", "connection list"}
	groups := []string{"", "user", "session", "memory", "message", "connection"}
	help := func(want string, args ...string) {
		t.Helper()
		code, stdout, stderr := run(args...)
		if code != 0 || !strings.HasPrefix(stdout, want) || stderr != "" {
			t.Errorf("%q: %d %q %q", args, code, stdout, stderr)
		}
	}
	usage := func(want string, args ...string) {
		t.Helper()
		code, stdout, stderr := run(args...)
		if code != 2 || stdout != "" || !strings.HasPrefix(stderr, want) || !strings.Contains(stderr, "\nusage: agents-watercooler-mcp ") ||
			!strings.HasSuffix(stderr, " --help' for details.\n") {
			t.Errorf("%q: %d %q %q", args, code, stdout, stderr)
		}
	}
	for _, c := range commands {
		words := strings.Fields(c)
		want := "usage: agents-watercooler-mcp " + c
		help(want, append(append([]string{}, words...), "--help")...)
		help(want, append(append([]string{}, words...), "-h")...)
		help(want, append([]string{"help"}, words...)...)
		usage("agents-watercooler-mcp "+c+": flag provided but not defined: -nope\n", append(append([]string{}, words...), "--nope")...)
	}
	for _, g := range groups {
		words := strings.Fields(g)
		prog := strings.TrimSpace("agents-watercooler-mcp " + g)
		for _, h := range []string{"help", "--help", "-help", "-h"} {
			help("usage: "+prog+" ", append(append([]string{}, words...), h)...)
		}
		help("usage: "+prog+" ", append([]string{"help"}, words...)...)
		usage(prog+": a command is required\n", words...)
		usage(prog+": unknown command \"nope\"\n", append(append([]string{}, words...), "nope")...)
	}
	usage("agents-watercooler-mcp: unknown command \"nope\"\n", "help", "nope")
	for _, v := range []string{"version", "--version", "-version"} {
		if code, stdout, stderr := run(v); code != 0 || !strings.HasPrefix(stdout, "agents-watercooler-mcp ") || stderr != "" {
			t.Errorf("%s: %d %q %q", v, code, stdout, stderr)
		}
	}
}

// What the command line alone shows to be wrong is exit code 2, also when the database file is
// missing. A failure that shows only while running is exit code 1.
func TestExitCodes(t *testing.T) {
	dir := t.TempDir()
	db, missing := filepath.Join(dir, "x.db"), filepath.Join(dir, "none.db")
	if code, _, stderr := run("user", "add", "alice", "--db", db); code != 0 {
		t.Fatal(stderr)
	}
	// help is a valid user name, not a request for help.
	if code, stdout, stderr := run("user", "add", "help", "--db", db); code != 0 || !strings.HasPrefix(stdout, "awm_") {
		t.Errorf("user add help: %d %q %q", code, stdout, stderr)
	}
	for _, tc := range []struct {
		code int
		want string
		args []string
	}{
		{2, "takes no argument", []string{"serve", "extra"}},
		{2, "--max-unread 0", []string{"serve", "--max-unread", "0"}},
		{2, "--allow-remote", []string{"serve", "--listen", "0.0.0.0:0"}},
		{2, "--listen", []string{"serve", "--listen", "nonsense"}},
		{2, "use a port from 0 to 65535", []string{"serve", "--listen", "127.0.0.1:99999"}},
		{2, "use a port from 0 to 65535", []string{"serve", "--listen", "127.0.0.1:-1"}},
		{2, "use a port from 0 to 65535", []string{"serve", "--listen", "127.0.0.1:99999999999999999999"}},
		{2, "takes no argument", []string{"version", "extra"}},
		{2, "invalid user name", []string{"user", "add", "a b", "--db", missing}},
		{2, "reserved", []string{"user", "add", "local", "--db", missing}},
		{2, "invalid user name", []string{"session", "list", "--user", "a b", "--db", missing}},
		{2, "invalid user name", []string{"session", "remove", "a b/c", "--db", missing}},
		{2, "invalid name", []string{"session", "remove", "alice/a b", "--db", missing}},
		{2, "invalid user name", []string{"message", "list", "--user", "a b", "--db", missing}},
		{2, "invalid user name", []string{"export", "--user", "a b", "--out", dir, "--db", missing}},
		{2, "--db must not contain '?'", []string{"user", "add", "bob", "--db", db + "?x"}},
		{2, "--db must not contain '?'", []string{"user", "list", "--db", db + "?x"}},
		{2, "--db must not contain '?'", []string{"memory", "list", "--db", db + "?x"}},
		{2, "--db must not be empty", []string{"message", "list", "--db", ""}},
		{1, "does not exist", []string{"user", "list", "--db", missing}},
		{1, "no such user", []string{"user", "remove", "nobody", "--yes", "--db", db}},
		{1, "run again with --yes", []string{"user", "remove", "alice", "--db", db}},
	} {
		code, stdout, stderr := run(tc.args...)
		if code != tc.code || stdout != "" || !strings.Contains(stderr, tc.want) {
			t.Errorf("%q: %d %q %q, want %d and %q", tc.args, code, stdout, stderr, tc.code, tc.want)
		}
	}
}

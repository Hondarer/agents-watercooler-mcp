package cmdline

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

// demo is a group with a command that prints its arguments and a nested group.
func demo() *Group {
	echo := func(f *Flags, args []string, stdout, stderr io.Writer) int {
		value := f.String("value", "", "a value")
		f.Bool("yes", false, "a switch")
		pos, code, ok := f.Parse(args, stdout, stderr)
		if !ok {
			return code
		}
		if len(pos) > 3 {
			return f.Fail(stderr, "takes at most %d arguments", 3)
		}
		fmt.Fprintf(stdout, "%q %q\n", pos, *value)
		return ExitOK
	}
	return &Group{
		Prog:  "demo",
		Notes: "Some notes.",
		Commands: []Command{
			{Name: "echo", Args: "[--value V] ARG...", Summary: "print the arguments", Details: "More about echo.", Run: echo},
			{Name: "sub", Args: "echo ...", Summary: "a nested group", Group: &Group{
				Prog:     "demo sub",
				Commands: []Command{{Name: "echo", Args: "ARG", Summary: "print one argument", Run: echo}},
			}},
			{Name: "gone", Hidden: true, Run: func(f *Flags, _ []string, _, stderr io.Writer) int {
				return f.Fail(stderr, "was removed")
			}},
		},
	}
}

func TestGroup(t *testing.T) {
	const echoUsage = "usage: demo echo [--value V] ARG...\n"
	const pointer = "Run 'demo echo --help' for details.\n"
	for _, tc := range []struct {
		args           string
		code           int
		stdout, stderr string // substrings; "" means that nothing is written
	}{
		{"echo a --value x b", ExitOK, `["a" "b"] "x"`, ""},
		{"echo help", ExitOK, `["help"] ""`, ""},
		{"echo --help", ExitOK, echoUsage + "\nprint the arguments.\nMore about echo.\n\noptions:\n", ""},
		{"echo a -h", ExitOK, echoUsage, ""},
		{"help echo", ExitOK, echoUsage, ""},
		{"help sub echo", ExitOK, "usage: demo sub echo ARG\n", ""},
		{"sub help echo", ExitOK, "usage: demo sub echo ARG\n", ""},
		{"help sub", ExitOK, "usage: demo sub echo ARG\n\ncommands:\n", ""},
		{"help", ExitOK, "\ncommands:\n  echo  print the arguments\n  sub   a nested group\n\nSome notes.\n", ""},
		{"-h", ExitOK, "Run 'demo help COMMAND' for help with a command.\n", ""},
		{"help --help", ExitOK, "commands:", ""},
		{"echo --nope", ExitUsage, "", "demo echo: flag provided but not defined: -nope\n" + echoUsage + pointer},
		{"echo --value", ExitUsage, "", "demo echo: flag needs an argument: -value\n" + echoUsage + pointer},
		{"echo a b c d", ExitUsage, "", "demo echo: takes at most 3 arguments\n" + echoUsage + pointer},
		{"nope", ExitUsage, "", "demo: unknown command \"nope\"\n" + echoUsage + "       demo sub echo ...\nRun 'demo --help' for details.\n"},
		{"help nope", ExitUsage, "", `demo: unknown command "nope"`},
		{"sub", ExitUsage, "", "demo sub: a command is required\nusage: demo sub echo ARG\n"},
		{"", ExitUsage, "", "demo: a command is required\n"},
		{"gone", ExitUsage, "", "demo gone: was removed\n"},
	} {
		var stdout, stderr bytes.Buffer
		code := demo().Run(strings.Fields(tc.args), &stdout, &stderr)
		if code != tc.code || !matches(stdout.String(), tc.stdout) || !matches(stderr.String(), tc.stderr) {
			t.Errorf("%q: exit code %d, want %d\nstdout: %s\nstderr: %s", tc.args, code, tc.code, &stdout, &stderr)
		}
	}
	var help bytes.Buffer
	demo().PrintHelp(&help)
	if strings.Contains(help.String(), "gone") {
		t.Errorf("the help shows a hidden command:\n%s", &help)
	}
}

func matches(got, want string) bool {
	return (got == "") == (want == "") && strings.Contains(got, want)
}

func TestParseArguments(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		pos   []string
		value string
		yes   bool
	}{
		{[]string{"first", "--value", "--", "second", "--", "-third"}, []string{"first", "second", "-third"}, "--", false},
		{[]string{"--yes", "a", "-"}, []string{"a", "-"}, "", true},
		{[]string{"a", "--value=x", "--", "--yes"}, []string{"a", "--yes"}, "x", false},
	} {
		f := NewFlags("demo", "usage: demo\n")
		value := f.String("value", "", "")
		yes := f.Bool("yes", false, "")
		pos, code, ok := f.Parse(tc.args, io.Discard, io.Discard)
		if !ok || code != ExitOK || !slices.Equal(pos, tc.pos) || *value != tc.value || *yes != tc.yes {
			t.Errorf("%q: %q %q %v (%d, %v)", tc.args, pos, *value, *yes, code, ok)
		}
	}
}

// Package cmdline holds the conventions of the agents-watercooler-mcp command line: the tables of
// subcommands with their help, the parsing of options, and the exit codes that every subcommand
// shares. Help that was asked for goes to standard output with exit code 0. Wrong usage goes to
// standard error with exit code 2: the message, the usage lines and a pointer to the help.
//
// It depends on no other package of this module.
package cmdline

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

// Exit codes of every subcommand. The commands that call a server add their own (see package
// watercoolercli).
const (
	ExitOK      = 0 // success, and help that was asked for
	ExitFailure = 1 // the command could not be done: no such user, a missing file, a port in use
	ExitUsage   = 2 // the command line alone shows the mistake: an unknown option, an invalid name or value
)

// Command is one entry of a Group: either a command to run or a nested group.
type Command struct {
	Name    string
	Args    string // the arguments as the usage line shows them
	Summary string // one line, without a period
	Details string // more help text, shown only in the help of the command itself
	// Run gets the flags of the command without options; it registers them and calls Parse.
	Run func(f *Flags, args []string, stdout, stderr io.Writer) int
	// Group is run instead of Run when it is set.
	Group *Group
	// Hidden leaves the command out of the help: an alias, or a command that was removed and
	// only tells so.
	Hidden bool
}

// Group chooses one of its commands by the first argument.
type Group struct {
	Prog     string // the command line up to the group, such as "agents-watercooler-mcp user"
	Commands []Command
	Notes    string // help text below the list of commands
}

func isHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "-help" || arg == "--help"
}

// Run runs the command named by args[0] with the rest of args and returns the exit code.
// "help", -h and --help print the help of the group; "help COMMAND ..." prints the help of
// COMMAND, which may be a command of a nested group ("help user add").
func (g *Group) Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return g.Fail(stderr, "a command is required")
	}
	name, rest := args[0], args[1:]
	if isHelp(name) {
		if len(rest) == 0 || isHelp(rest[0]) {
			g.PrintHelp(stdout)
			return ExitOK
		}
		name = rest[0]
		rest = append(append([]string{}, rest[1:]...), "--help")
	}
	for _, c := range g.Commands {
		if c.Name != name {
			continue
		}
		if c.Group != nil {
			return c.Group.Run(rest, stdout, stderr)
		}
		return c.Run(g.flags(c), rest, stdout, stderr)
	}
	return g.Fail(stderr, "unknown command %q", name)
}

func (g *Group) flags(c Command) *Flags {
	prog := g.Prog + " " + c.Name
	help := "usage: " + strings.TrimSpace(prog+" "+c.Args) + "\n\n" + c.Summary + ".\n"
	if c.Details != "" {
		help += c.Details + "\n"
	}
	return NewFlags(prog, help)
}

// synopsis returns one usage line per command.
func (g *Group) synopsis() string {
	var b strings.Builder
	lead := "usage: "
	for _, c := range g.Commands {
		if c.Hidden {
			continue
		}
		b.WriteString(lead + strings.TrimSpace(g.Prog+" "+c.Name+" "+c.Args) + "\n")
		lead = "       "
	}
	return b.String()
}

// PrintHelp writes the usage lines, the list of commands and the notes.
func (g *Group) PrintHelp(w io.Writer) {
	width := 0
	for _, c := range g.Commands {
		if !c.Hidden {
			width = max(width, len(c.Name))
		}
	}
	var b strings.Builder
	b.WriteString(g.synopsis() + "\ncommands:\n")
	for _, c := range g.Commands {
		if !c.Hidden {
			fmt.Fprintf(&b, "  %-*s  %s\n", width, c.Name, c.Summary)
		}
	}
	if g.Notes != "" {
		b.WriteString("\n" + g.Notes + "\n")
	}
	fmt.Fprintf(&b, "\nRun '%s help COMMAND' for help with a command.\n", g.Prog)
	_, _ = io.WriteString(w, b.String())
}

// Fail reports wrong usage of the group and returns ExitUsage.
func (g *Group) Fail(stderr io.Writer, format string, a ...any) int {
	return fail(stderr, g.Prog, g.synopsis(), fmt.Sprintf(format, a...))
}

// Flags parses the options and the arguments of one command.
type Flags struct {
	*flag.FlagSet
	prog, help string
}

// NewFlags returns the flags of the command prog. help is its help text without the options; it
// starts with the usage lines, which end at the first blank line.
func NewFlags(prog, help string) *Flags {
	fs := flag.NewFlagSet(prog, flag.ContinueOnError)
	// Parse reports the errors and prints the help, so the flag package must not.
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return &Flags{FlagSet: fs, prog: prog, help: help}
}

// Parse parses args and returns the positional arguments with ok set. Otherwise it has printed
// the help or a usage error, and returns the exit code. Options may come before or after the
// positional arguments, as in "user add alice --db x.db"; "--" ends them.
//
// The word help is not a request for help here: it is a valid user name ("user add help").
func (f *Flags) Parse(args []string, stdout, stderr io.Writer) (pos []string, code int, ok bool) {
	pos, err := f.parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		f.PrintHelp(stdout)
		return nil, ExitOK, false
	case err != nil:
		return nil, f.Fail(stderr, "%v", err), false
	}
	return pos, ExitOK, true
}

func (f *Flags) parse(args []string) ([]string, error) {
	var pos []string
	for len(args) > 0 {
		arg := args[0]
		if arg == "--" {
			return append(pos, args[1:]...), nil
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			pos = append(pos, arg)
			args = args[1:]
			continue
		}

		// Parse one option at a time so that -- ends option parsing only
		// when it is not consumed as an option value.
		option, _, hasValue := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-"), "=")
		n := 1
		if fl := f.Lookup(option); fl != nil && !hasValue && len(args) > 1 {
			boolean, ok := fl.Value.(interface{ IsBoolFlag() bool })
			if !ok || !boolean.IsBoolFlag() {
				n++
			}
		}
		if err := f.FlagSet.Parse(args[:n]); err != nil {
			return nil, err
		}
		args = args[n:]
	}
	return pos, nil
}

// PrintHelp writes the help text and the options.
func (f *Flags) PrintHelp(w io.Writer) {
	var b strings.Builder
	b.WriteString(f.help)
	hasFlags := false
	f.VisitAll(func(*flag.Flag) { hasFlags = true })
	if hasFlags {
		b.WriteString("\noptions:\n")
		f.SetOutput(&b)
		f.PrintDefaults()
		f.SetOutput(io.Discard)
	}
	_, _ = io.WriteString(w, b.String())
}

// Fail reports wrong usage of the command and returns ExitUsage.
func (f *Flags) Fail(stderr io.Writer, format string, a ...any) int {
	synopsis, _, _ := strings.Cut(f.help, "\n\n")
	return fail(stderr, f.prog, synopsis+"\n", fmt.Sprintf(format, a...))
}

func fail(stderr io.Writer, prog, synopsis, message string) int {
	fmt.Fprintf(stderr, "%s: %s\n%sRun '%s --help' for details.\n", prog, message, synopsis, prog)
	return ExitUsage
}

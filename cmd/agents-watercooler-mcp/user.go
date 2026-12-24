package main

import (
	"context"
	"fmt"
	"io"
	"net/netip"
	"strings"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/auth"
	"github.com/hondarer/agents-watercooler-mcp/internal/cmdline"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/netsrc"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

const (
	exitOK   = cmdline.ExitOK
	exitFail = cmdline.ExitFailure
)

// runner adapts a function that serves several commands of a group to cmdline.Command.
func runner(ctx context.Context, cmd string, run func(context.Context, string, *cmdline.Flags, []string, io.Writer, io.Writer) int) func(*cmdline.Flags, []string, io.Writer, io.Writer) int {
	return func(flags *cmdline.Flags, args []string, stdout, stderr io.Writer) int {
		return run(ctx, cmd, flags, args, stdout, stderr)
	}
}

const durationHelp = "A DURATION is counted from now and is at least 1s, such as 90d, 1d12h or 36h (d is 24 hours)."

func userGroup(ctx context.Context) *cmdline.Group {
	return &cmdline.Group{
		Prog: "agents-watercooler-mcp user",
		Commands: []cmdline.Command{
			{Name: "add", Args: "<name> [--admin] [--expires-in DURATION] [--db FILE]", Summary: "create a user and print its token",
				Details: store.UserNameRule + " The name local is reserved.\n" + durationHelp + " Without --expires-in, the token does not expire.",
				Run:     runner(ctx, "add", runUser)},
			{Name: "role", Args: "<name> (admin|member) [--db FILE]", Summary: "change the role of a user", Run: runner(ctx, "role", runUser)},
			{Name: "allow-from", Args: "<name> (<addr|CIDR>... | --any) [--db FILE]", Summary: "replace the addresses a token may connect from",
				Details: "It replaces the whole list and prints it in canonical form. --any clears it. user list shows a cleared list as - in ALLOW_FROM.",
				Run:     runner(ctx, "allow-from", runUser)},
			{Name: "list", Args: "[--db FILE]", Summary: "list the users", Run: runner(ctx, "list", runUser)},
			{Name: "rotate", Args: "<name> [--expires-in DURATION] [--db FILE]", Summary: "print a new token; the old one stops working",
				Details: durationHelp + " Without --expires-in, the token does not expire; the expiry of the previous token is not kept.",
				Run:     runner(ctx, "rotate", runUser)},
			{Name: "expiry", Args: "<name> (--in DURATION | --never) [--db FILE]", Summary: "change only the expiry of the token",
				Details: durationHelp, Run: runner(ctx, "expiry", runUser)},
			{Name: "remove", Args: "<name> --yes [--db FILE]", Summary: "delete the user, its sessions, messages and memories",
				Details: "Without --yes, it prints what would be deleted, deletes nothing and exits with 1.", Run: runner(ctx, "remove", runUser)},
		},
		Notes: store.UserNameRule + " The name local is reserved.\n" +
			"The commands open the database file directly and work while a server uses it.\n" +
			"Put options before -- to pass a name starting with a hyphen.",
	}
}

// expiryFlag is a duration flag of at least a second (see config.ParseDuration), and
// records whether it was given.
type expiryFlag struct {
	d   time.Duration
	set bool
}

func (f *expiryFlag) String() string {
	if f == nil || !f.set {
		return ""
	}
	return config.FormatDuration(f.d)
}

func (f *expiryFlag) Set(s string) error {
	d, err := config.ParseDuration(s)
	if err != nil {
		return err
	}
	// The expiry is stored in milliseconds, so a duration below 1ms could make a token that is
	// expired when it is issued. The minimum of 1s rules that out.
	if d < time.Second {
		return fmt.Errorf("invalid duration %q: must be at least 1s", s)
	}
	f.d, f.set = d, true
	return nil
}

// expiresAt returns the time the duration ends, counted from now, or the zero time (no
// expiry) when the flag was not given.
func (f *expiryFlag) expiresAt(now time.Time) time.Time {
	if !f.set {
		return time.Time{}
	}
	return now.Add(f.d)
}

// formatExpiry renders an expiry for the output of the commands: RFC 3339 in UTC, or "-" for
// none.
func formatExpiry(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.UTC().Format(time.RFC3339)
}

// expiryGuidance is the line of the token guidance that states the expiry.
func expiryGuidance(stderr io.Writer, name string, expiresAt time.Time) {
	if expiresAt.IsZero() {
		fmt.Fprintf(stderr, "The token of user %s does not expire.\n", name)
		return
	}
	fmt.Fprintf(stderr, "The token of user %s expires at %s.\n", name, formatExpiry(expiresAt))
}

// runUser runs one command of the user subcommand and returns the exit code. add and rotate write
// only the token to stdout, and the guidance to stderr. The other commands write their result to
// stdout. Errors go to stderr.
func runUser(ctx context.Context, cmd string, flags *cmdline.Flags, args []string, stdout, stderr io.Writer) int {
	db := flags.String("db", config.Default().DBPath, "SQLite database file")
	var yes *bool
	if cmd == "remove" {
		yes = flags.Bool("yes", false, "remove without asking: required")
	}
	var expiresIn, in expiryFlag
	var never *bool
	var admin, allowAny bool
	switch cmd {
	case "add":
		flags.Var(&expiresIn, "expires-in", "the token expires after this `DURATION` from now (90d, 1d12h, 36h); none when omitted")
		flags.BoolVar(&admin, "admin", false, "create an administrator (a member, when omitted)")
	case "rotate":
		flags.Var(&expiresIn, "expires-in", "the token expires after this `DURATION` from now (90d, 1d12h, 36h); none when omitted")
	case "expiry":
		flags.Var(&in, "in", "the token expires after this `DURATION` from now (90d, 1d12h, 36h)")
		never = flags.Bool("never", false, "the token does not expire")
	case "allow-from":
		flags.BoolVar(&allowAny, "any", false, "clear the list: the token may be used from any address")
	}
	pos, code, ok := flags.Parse(args, stdout, stderr)
	if !ok {
		return code
	}
	switch cmd {
	case "list":
		if len(pos) != 0 {
			return flags.Fail(stderr, "takes no argument")
		}
	case "role":
		if len(pos) != 2 {
			return flags.Fail(stderr, "takes a user name and a role")
		}
	case "allow-from":
		if len(pos) == 0 {
			return flags.Fail(stderr, "takes a user name")
		}
		if allowAny == (len(pos) > 1) {
			return flags.Fail(stderr, "takes one of addresses and --any")
		}
	default:
		if len(pos) != 1 {
			return flags.Fail(stderr, "takes one user name")
		}
	}
	if cmd == "expiry" && in.set == *never {
		return flags.Fail(stderr, "takes one of --in DURATION and --never")
	}
	var err error
	if cmd != "list" {
		if pos[0], err = store.NormalizeManagedUser(pos[0]); err != nil {
			return flags.Fail(stderr, "%v", err)
		}
	}
	if cmd == "role" && pos[1] != store.RoleAdmin && pos[1] != store.RoleMember {
		return flags.Fail(stderr, "the role is admin or member")
	}
	if cmd == "allow-from" && !allowAny {
		if _, err := netsrc.Normalize(pos[1:]); err != nil {
			return flags.Fail(stderr, "%v", err)
		}
	}
	// Only add may create the database: the other commands act on users that must exist.
	open := openExisting
	if cmd == "add" {
		open = openDatabase
	}
	st, code := open(ctx, flags, *db, stderr)
	if st == nil {
		return code
	}
	defer st.Close()

	switch cmd {
	case "add":
		err = userAdd(ctx, st, pos[0], *db, expiresIn.expiresAt(time.Now()), admin, stdout, stderr)
	case "list":
		err = userList(ctx, st, stdout)
	case "role":
		err = userRole(ctx, st, pos[0], pos[1], stdout)
	case "allow-from":
		var sources []string
		if !allowAny {
			sources = pos[1:]
		}
		err = userAllowFrom(ctx, st, pos[0], sources, stdout)
	case "rotate":
		err = userRotate(ctx, st, pos[0], *db, expiresIn.expiresAt(time.Now()), stdout, stderr)
	case "expiry":
		err = userExpiry(ctx, st, pos[0], in.expiresAt(time.Now()), stdout)
	case "remove":
		err = userRemove(ctx, st, pos[0], *yes, stdout, stderr)
	}
	if err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
		return exitFail
	}
	return exitOK
}

// tokenGuidance is written to stderr after a token is printed.
func tokenGuidance(stderr io.Writer, name, db string) {
	fmt.Fprintf(stderr, "The token of user %s is printed above. It is shown only this once: the database keeps only its hash, so it cannot be read again.\n", name)
	fmt.Fprintln(stderr, "Register the server in the user's agents with the HTTP header \"Authorization: Bearer <token>\" (see the user guide for each agent).")
	fmt.Fprintf(stderr, "If the token leaks, issue a new one with: agents-watercooler-mcp user rotate --db %s -- %s\n", db, name)
}

func userAdd(ctx context.Context, st *store.Store, name, db string, expiresAt time.Time, admin bool, stdout, stderr io.Writer) error {
	token, err := auth.NewToken()
	if err != nil {
		return err
	}
	var opts []store.AddUserOption
	if admin {
		opts = append(opts, store.WithRole(store.RoleAdmin))
	}
	if _, err := st.AddUser(ctx, name, auth.Hash(token), expiresAt, opts...); err != nil {
		return err
	}
	fmt.Fprintln(stdout, token)
	tokenGuidance(stderr, name, db)
	expiryGuidance(stderr, name, expiresAt)
	return nil
}

func userRotate(ctx context.Context, st *store.Store, name, db string, expiresAt time.Time, stdout, stderr io.Writer) error {
	token, err := auth.NewToken()
	if err != nil {
		return err
	}
	if err := st.RotateToken(ctx, name, auth.Hash(token), expiresAt); err != nil {
		return err
	}
	fmt.Fprintln(stdout, token)
	fmt.Fprintf(stderr, "The previous token of user %s no longer works; its sessions and messages are kept.\n", name)
	tokenGuidance(stderr, name, db)
	expiryGuidance(stderr, name, expiresAt)
	return nil
}

// userExpiry changes the expiry of the user's token (the zero time for none) and prints the
// result in one line. The token stays the same; an expired token works again when the new
// expiry is later than now.
func userExpiry(ctx context.Context, st *store.Store, name string, expiresAt time.Time, stdout io.Writer) error {
	if err := st.SetTokenExpiry(ctx, name, expiresAt); err != nil {
		return err
	}
	if expiresAt.IsZero() {
		fmt.Fprintf(stdout, "the token of user %s does not expire\n", name)
	} else {
		fmt.Fprintf(stdout, "the token of user %s expires at %s\n", name, formatExpiry(expiresAt))
	}
	return nil
}

// userRole sets the role and prints the user name and the new role in one line.
func userRole(ctx context.Context, st *store.Store, name, role string, stdout io.Writer) error {
	if err := st.SetUserRole(ctx, name, role); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "the role of user %s is %s\n", name, role)
	return nil
}

// userAllowFrom replaces the addresses the user's token may connect from and prints the user
// name and the canonical list in one line. An empty sources (the --any flag) clears the list,
// which the line reports as "any".
func userAllowFrom(ctx context.Context, st *store.Store, name string, sources []string, stdout io.Writer) error {
	prefixes, err := st.SetAllowedSources(ctx, name, sources)
	if err != nil {
		return err
	}
	list := "any"
	if len(prefixes) > 0 {
		list = formatAllowedSources(prefixes)
	}
	fmt.Fprintf(stdout, "user %s may connect from %s\n", name, list)
	return nil
}

// formatAllowedSources renders a canonical allow list as one comma-separated field. The
// prefixes are already in the order ListUsers returns. An empty list is not passed here:
// user list prints "-" for it, like its other empty columns, and user allow-from prints "any".
func formatAllowedSources(prefixes []netip.Prefix) string {
	parts := make([]string, len(prefixes))
	for i, p := range prefixes {
		parts[i] = p.String()
	}
	return strings.Join(parts, ",")
}

// userList prints a header line and one line per user, in columns aligned with spaces (see
// table): name, role, creation time, number of sessions, last use, the expiry of its token,
// and the addresses the token may connect from.
// The role is member or admin. The allow list is the comma-separated canonical prefixes, or
// "-" when the user may connect from anywhere (the user local has no list). The last use is
// the later of the last request with the user's token and the last activity of its sessions
// ("-" for neither). Times are RFC 3339 in UTC. "-" is also an expiry that was not set.
func userList(ctx context.Context, st *store.Store, stdout io.Writer) error {
	users, err := st.ListUsers(ctx)
	if err != nil {
		return err
	}
	tw := newTable(stdout)
	fmt.Fprintln(tw, "NAME\tROLE\tCREATED\tSESSIONS\tLAST_USED\tEXPIRES\tALLOW_FROM")
	for _, u := range users {
		last := "-"
		if !u.LastUsedAt.IsZero() {
			last = u.LastUsedAt.Format(time.RFC3339)
		}
		allow := "-"
		if len(u.AllowedSources) > 0 {
			allow = formatAllowedSources(u.AllowedSources)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\t%s\t%s\n",
			u.Name, u.Role, u.CreatedAt.Format(time.RFC3339), u.Sessions, last, formatExpiry(u.TokenExpiresAt), allow)
	}
	return tw.Flush()
}

func userRemove(ctx context.Context, st *store.Store, name string, yes bool, stdout, stderr io.Writer) error {
	if !yes {
		data, err := st.CountUserData(ctx, name)
		if err != nil {
			return err
		}
		return fmt.Errorf("removing user %s would delete %s; nothing was removed: run again with --yes to remove them", name, describeData(data))
	}
	data, err := st.RemoveUser(ctx, name)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "removed user %s: %s\n", name, describeData(data))
	return nil
}

func describeData(d store.UserData) string {
	return plural(d.Sessions, "session", "sessions") + ", " + plural(d.Messages, "message", "messages") + ", " +
		plural(d.Deliveries, "delivery", "deliveries") + ", " + plural(d.Memories, "memory", "memories")
}

// plural renders a count with the form of the noun it takes in English: 1 session, 2 sessions.
// The administration commands and the log lines use it for every count they print.
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

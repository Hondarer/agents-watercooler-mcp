package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hondarer/agents-watercooler-mcp/internal/cmdline"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/export"
	"github.com/hondarer/agents-watercooler-mcp/internal/names"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

// The session, memory, message and export subcommands open the database file directly, as the user
// subcommand does, and work while a server uses it. They use the exit codes of the user subcommand.
// Each read is one transaction, so the rows are the database at one moment.

func sessionGroup(ctx context.Context) *cmdline.Group {
	return &cmdline.Group{
		Prog: "agents-watercooler-mcp session",
		Commands: []cmdline.Command{
			{Name: "list", Args: "[--user NAME] [--db FILE]", Summary: "list the sessions", Run: runner(ctx, "list", runSession)},
			{Name: "remove", Args: "<user>/<name> --yes [--db FILE]", Summary: "delete the session, its messages and deliveries",
				Details: "An agent joined as a removed session gets an error at its next tool call and can join again.\n" +
					"Without --yes, it prints what would be deleted, deletes nothing and exits with 1.",
				Run: runner(ctx, "remove", runSession)},
		},
		Notes: "The commands open the database file directly and work while a server uses it.\n" +
			"Put options before -- to pass an address starting with a hyphen.",
	}
}

// openExisting opens the database file for a command that needs it to exist. It returns the
// exit code to use when it fails.
func openExisting(ctx context.Context, flags *cmdline.Flags, db string, stderr io.Writer) (*store.Store, int) {
	if err := config.CheckDBPath(db); err != nil {
		return nil, flags.Fail(stderr, "%v", err)
	}
	if _, err := os.Stat(db); errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: the database file %s does not exist: check --db\n", db)
		return nil, exitFail
	}
	return openDatabase(ctx, flags, db, stderr)
}

// openDatabase is openExisting for a command that may create the file.
func openDatabase(ctx context.Context, flags *cmdline.Flags, db string, stderr io.Writer) (*store.Store, int) {
	if err := config.CheckDBPath(db); err != nil {
		return nil, flags.Fail(stderr, "%v", err)
	}
	st, err := store.Open(ctx, db)
	if err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
		return nil, exitFail
	}
	return st, exitOK
}

// runSession runs one command of the session subcommand and returns the exit code.
func runSession(ctx context.Context, cmd string, flags *cmdline.Flags, args []string, stdout, stderr io.Writer) int {
	db := flags.String("db", config.Default().DBPath, "SQLite database file")
	var user *string
	var yes *bool
	if cmd == "list" {
		user = flags.String("user", "", "list only the sessions of this user")
	} else {
		yes = flags.Bool("yes", false, "remove without asking: required")
	}
	pos, code, ok := flags.Parse(args, stdout, stderr)
	if !ok {
		return code
	}
	var err error
	var owner, name string
	if cmd == "list" {
		if len(pos) != 0 {
			return flags.Fail(stderr, "takes no argument")
		}
	} else {
		var ok bool
		if len(pos) == 1 {
			owner, name, ok = strings.Cut(pos[0], "/")
		}
		if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
			return flags.Fail(stderr, "takes one session address: <user>/<name> (local/<name> for a session without a token)")
		}
	}
	if cmd == "list" {
		flags.Visit(func(f *flag.Flag) {
			if f.Name == "user" {
				*user, err = names.User(*user)
			}
		})
	} else {
		owner, err = names.User(owner)
		if err == nil {
			name, err = names.Session(name)
		}
	}
	if err != nil {
		return flags.Fail(stderr, "%v", err)
	}
	st, code := openExisting(ctx, flags, *db, stderr)
	if st == nil {
		return code
	}
	defer st.Close()

	if cmd == "list" {
		err = sessionList(ctx, st, *user, stdout)
	} else {
		if !*yes {
			data, err := st.CountSessionData(ctx, owner, name)
			if err != nil {
				fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
				return exitFail
			}
			fmt.Fprintf(stderr, "agents-watercooler-mcp: removing session %s/%s would delete %s; nothing was removed: run again with --yes to remove it\n",
				owner, name, describeSessionData(data))
			return exitFail
		}
		var data store.SessionData
		if data, err = st.RemoveSession(ctx, owner, name); err == nil {
			fmt.Fprintf(stdout, "removed session %s/%s: %s\n", owner, name, describeSessionData(data))
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
		return exitFail
	}
	return exitOK
}

// sessionList prints a header line and one line per session, in address order, in columns
// aligned with spaces (see table): address (user/name), agent, last use (RFC 3339 in UTC), number of unread messages,
// repository and branch. An empty value is printed as "-".
func sessionList(ctx context.Context, st *store.Store, user string, stdout io.Writer) error {
	sessions, err := st.AllSessions(ctx, user)
	if err != nil {
		return err
	}
	tw := newTable(stdout)
	fmt.Fprintln(tw, "ADDRESS\tAGENT\tLAST_USED\tUNREAD\tREPOSITORY\tBRANCH")
	for _, s := range sessions {
		fmt.Fprintf(tw, "%s/%s\t%s\t%s\t%d\t%s\t%s\n", s.UserName, s.Name, orDash(s.Agent), s.LastSeenAt.Format(time.RFC3339), s.Unread, orDash(s.Repository), orDash(s.Branch))
	}
	return tw.Flush()
}

func describeSessionData(d store.SessionData) string {
	return plural(d.Messages, "message", "messages") + ", " + plural(d.Deliveries, "delivery", "deliveries")
}

func exportCommand(ctx context.Context) cmdline.Command {
	return cmdline.Command{
		Name:    "export",
		Args:    "[--user NAME] [--scope KIND [--scope-id ID]] [--since TIME] [--until TIME] --out DIR [--format markdown] [--db FILE]",
		Summary: "write messages and memories as Markdown files",
		Details: "It writes under DIR/" + export.ChatDir + " one file per conversation and under DIR/" + export.MemoryDir + " one file per scope of memories.\n" +
			"Without a filter, every message and memory is written. With a filter, only the files that contain a selected record are written.\n" +
			"Files of the same name are overwritten; other files are left alone. It works while a server uses the database.\n" +
			"--user, --scope, --scope-id, --since and --until mean the same as for message list. For a memory, --user matches\n" +
			"a user scope with that identifier or a memory that user created, and --since and --until use the time it was updated.\n" +
			"--scope-id needs --scope.",
		Run: runner(ctx, "export", runExport),
	}
}

// runExport runs the export subcommand and returns the exit code.
func runExport(ctx context.Context, _ string, flags *cmdline.Flags, args []string, stdout, stderr io.Writer) int {
	db := flags.String("db", config.Default().DBPath, "SQLite database file")
	out := flags.String("out", "", "directory to write into (created when missing): required")
	format := flags.String("format", "markdown", "file format: markdown (the only one)")
	user, scope, scopeID, since, until := addFilterFlags(flags)
	pos, code, ok := flags.Parse(args, stdout, stderr)
	if !ok {
		return code
	}
	switch {
	case len(pos) > 0:
		return flags.Fail(stderr, "takes no argument (got %q)", pos[0])
	case *out == "":
		return flags.Fail(stderr, "needs --out DIR")
	case *format != "markdown":
		return flags.Fail(stderr, "unknown --format %q: the only format is markdown", *format)
	}
	filter, err := filterFromFlags(flags, *user, *scope, *scopeID, *since, *until)
	if err != nil {
		return flags.Fail(stderr, "%v", err)
	}
	st, code := openExisting(ctx, flags, *db, stderr)
	if st == nil {
		return code
	}
	defer st.Close()
	// No filter runs Export itself, which is the unfiltered read.
	read := func(onMessage func(store.ExportMessage) error, onMemory func(store.Memory) error) error {
		return st.Export(ctx, onMessage, onMemory)
	}
	if !filter.IsZero() {
		read = func(onMessage func(store.ExportMessage) error, onMemory func(store.Memory) error) error {
			return st.ExportSelected(ctx, filter, onMessage, onMemory)
		}
	}
	sum, err := export.WriteMarkdown(*out, read)
	if err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
		return exitFail
	}
	fmt.Fprintf(stdout, "exported %s and %s to %s in %s\n", plural(sum.Messages, "message", "messages"),
		plural(sum.Memories, "memory", "memories"), plural(sum.Files, "file", "files"), *out)
	if filter.IsZero() {
		fmt.Fprintln(stderr, "The files contain the messages and memories of every user of the database: keep them where only the people who may read them can.")
	} else {
		fmt.Fprintln(stderr, "The files contain only the messages and memories that match the filter: keep them where only the people who may read them can.")
	}
	return exitOK
}

func memoryGroup(ctx context.Context) *cmdline.Group {
	return &cmdline.Group{
		Prog: "agents-watercooler-mcp memory",
		Commands: []cmdline.Command{
			{Name: "list", Args: "[--scope user|repository|branch|shared] [--scope-id ID] [--memory-half-life DURATION] [--memory-fade-threshold X] [--db FILE]",
				Summary: "list the memories with their retention scores",
				Details: "It uses the last recorded server settings, or built-in defaults when none are recorded. The common options override\n" +
					"those defaults, and the options per kind (--memory-user-half-life and so on) take precedence. --scope-id needs --scope.",
				Run: runner(ctx, "list", runMemory)},
			{Name: "remove", Args: "<ID> --yes [--db FILE]", Summary: "delete the memory",
				Details: "Without --yes, it prints what would be deleted, deletes nothing and exits with 1.", Run: runner(ctx, "remove", runMemory)},
		},
		Notes: "The commands open the database file directly and work while a server uses it.",
	}
}

// runMemory runs one command of the memory subcommand and returns the exit code.
func runMemory(ctx context.Context, cmd string, flags *cmdline.Flags, args []string, stdout, stderr io.Writer) int {
	db := flags.String("db", config.Default().DBPath, "SQLite database file")
	cfg := config.Default()
	var scope, scopeID *string
	var yes *bool
	var applyRetentionFlags func()
	if cmd == "list" {
		scope = flags.String("scope", "", "list only the memories of this scope kind: user, repository, branch or shared")
		scopeID = flags.String("scope-id", "", "with --scope, list only the memories of this scope identifier")
		applyRetentionFlags = addMemoryRetentionFlags(flags.FlagSet, &cfg, false)
	} else {
		yes = flags.Bool("yes", false, "remove without asking: required")
	}
	pos, code, ok := flags.Parse(args, stdout, stderr)
	if !ok {
		return code
	}
	var err error
	var id int64
	var scopeIDSet bool
	var common config.RetentionOverride
	if cmd == "list" {
		flags.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "scope-id":
				scopeIDSet = true
			case "memory-half-life":
				common.HalfLife = &cfg.MemoryHalfLife
			case "memory-fade-threshold":
				common.Threshold = &cfg.MemoryFadeThreshold
			}
		})
		switch {
		case len(pos) != 0:
			return flags.Fail(stderr, "takes no argument")
		case *scope != "" && !store.ValidScope(*scope):
			return flags.Fail(stderr, "unknown --scope %q: use user, repository, branch or shared", *scope)
		case scopeIDSet && *scope == "":
			return flags.Fail(stderr, "--scope-id needs --scope")
		}
		if err := config.ValidateFadeThreshold(cfg.MemoryFadeThreshold); err != nil {
			return flags.Fail(stderr, "%v", err)
		}
		applyRetentionFlags()
		if err := cfg.ValidateRetentionOverrides(); err != nil {
			return flags.Fail(stderr, "%v", err)
		}
	} else {
		if len(pos) == 1 {
			id, err = strconv.ParseInt(pos[0], 10, 64)
		}
		if len(pos) != 1 || err != nil || id < 1 {
			return flags.Fail(stderr, "takes one memory ID (a positive number, as memory list shows it)")
		}
	}
	st, code := openExisting(ctx, flags, *db, stderr)
	if st == nil {
		return code
	}
	defer st.Close()

	if cmd == "list" {
		policies, readErr := st.RecordedRetention(ctx)
		if readErr != nil {
			fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", readErr)
			return exitFail
		}
		for _, kind := range store.ScopeKinds() {
			policies.ByKind[kind] = cfg.MemoryRetentionByKind[kind].Apply(common.Apply(policies.For(kind)))
		}
		policies.Common = common.Apply(policies.Common)
		st.SetRetentionPolicies(policies)
		var idFilter *string
		if scopeIDSet {
			idFilter = scopeID
		}
		err = memoryList(ctx, st, *scope, idFilter, stdout)
	} else {
		if !*yes {
			m, err := st.MemoryByID(ctx, id)
			if err != nil {
				fmt.Fprintf(stderr, "agents-watercooler-mcp: memory %d: %v\n", id, err)
				return exitFail
			}
			fmt.Fprintf(stderr, "agents-watercooler-mcp: removing memory %d (scope %s %s: %s) would delete it; nothing was removed: run again with --yes to remove it\n",
				id, m.Scope.Kind, m.Scope.ID, memoryLabel(m))
			return exitFail
		}
		var m store.Memory
		if m, err = st.RemoveMemory(ctx, id); err == nil {
			fmt.Fprintf(stdout, "removed memory %d (scope %s %s: %s)\n", id, m.Scope.Kind, m.Scope.ID, memoryLabel(m))
		} else {
			err = fmt.Errorf("memory %d: %w", id, err)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
		return exitFail
	}
	return exitOK
}

// memoryLabel names a memory in one line: its title, or the first line of its body, with tabs
// replaced by spaces. A label longer than 40 characters is cut to 40 and "..." is appended.
func memoryLabel(m store.Memory) string {
	s := m.Title
	if s == "" {
		s, _, _ = strings.Cut(strings.TrimSpace(m.Body), "\n")
		s = strings.TrimSpace(s)
	}
	s = strings.ReplaceAll(s, "\t", " ")
	if r := []rune(s); len(r) > 40 {
		s = string(r[:40]) + "..."
	}
	return s
}

// memoryList prints a header line and one line per memory, in the order scope, scope ID, ID,
// in columns aligned with spaces (see table): ID, scope kind, scope ID ("-" for none), state (pinned, active or faded), retention
// score, last update (RFC 3339 in UTC), creator (user/session) and title.
func memoryList(ctx context.Context, st *store.Store, scope string, scopeID *string, stdout io.Writer) error {
	ms, err := st.ListMemories(ctx, scope, scopeID)
	if err != nil {
		return err
	}
	tw := newTable(stdout)
	fmt.Fprintln(tw, "ID\tSCOPE\tSCOPE_ID\tSTATE\tRETENTION\tUPDATED\tCREATED_BY\tTITLE")
	for _, m := range ms {
		state := "active"
		switch {
		case m.Pinned:
			state = "pinned"
		case m.Faded:
			state = "faded"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%.2f\t%s\t%s/%s\t%s\n", m.ID, m.Scope.Kind, orDash(m.Scope.ID), state, store.RoundRetention(m.Retention),
			m.UpdatedAt.Format(time.RFC3339), m.CreatedBy.User, m.CreatedBy.Session, memoryLabel(m))
	}
	return tw.Flush()
}

func messageGroup(ctx context.Context) *cmdline.Group {
	return &cmdline.Group{
		Prog: "agents-watercooler-mcp message",
		Commands: []cmdline.Command{
			{Name: "list", Args: "[--user NAME] [--scope KIND [--scope-id ID]] [--since TIME] [--until TIME] [--state queued|delivered|acked|expired] [--details] [--limit N] [--before-id ID] [--db FILE]",
				Summary: "list the messages, newest first, without the body",
				Details: "--before-id keeps the messages whose ID is smaller. --details adds one indented line per recipient\n" +
					"(user/name, state, and the time it entered that state).\n" +
					"--state keeps the messages that have at least one delivery in that state.\n" +
					"--since and --until are RFC 3339. --since is inclusive and --until is exclusive; both use the time the message was sent.\n" +
					"--user matches the stored name of the sender, the direct recipient or a delivery recipient, including a user that was removed.\n" +
					"--scope-id needs --scope.",
				Run: runner(ctx, "list", runMessage)},
			{Name: "show", Args: "<ID> [--db FILE]", Summary: "show one message with its body", Run: runner(ctx, "show", runMessage)},
		},
		Notes: "The commands open the database file directly and work while a server uses it.",
	}
}

func addFilterFlags(fs *cmdline.Flags) (user, scope, scopeID, since, until *string) {
	user = fs.String("user", "", "select records stored with this user name")
	scope = fs.String("scope", "", "select records of this scope kind: user, repository, branch or shared")
	scopeID = fs.String("scope-id", "", "with --scope, select records of this scope identifier")
	since = fs.String("since", "", "inclusive RFC 3339 lower bound of the time range")
	until = fs.String("until", "", "exclusive RFC 3339 upper bound of the time range")
	return
}

// filterFromFlags builds the filter. Every error is wrong usage.
func filterFromFlags(fs *cmdline.Flags, user, scope, scopeID, since, until string) (store.RecordFilter, error) {
	var f store.RecordFilter
	var userSet, scopeIDSet, sinceSet, untilSet bool
	fs.Visit(func(fl *flag.Flag) {
		switch fl.Name {
		case "user":
			userSet = true
		case "scope-id":
			scopeIDSet = true
		case "since":
			sinceSet = true
		case "until":
			untilSet = true
		}
	})
	if userSet {
		name, err := names.User(user)
		if err != nil {
			return store.RecordFilter{}, err
		}
		f.User = name
	}
	if scope != "" && !store.ValidScope(scope) {
		return store.RecordFilter{}, fmt.Errorf("unknown --scope %q: use user, repository, branch or shared", scope)
	}
	f.Scope = scope
	if scopeIDSet && scope == "" {
		return store.RecordFilter{}, errors.New("--scope-id needs --scope")
	}
	if scopeIDSet {
		f.HasScopeID = true
		f.ScopeID = scopeID
	}
	var err error
	if sinceSet {
		if f.Since, err = parseFilterTime("since", since); err != nil {
			return store.RecordFilter{}, err
		}
	}
	if untilSet {
		if f.Until, err = parseFilterTime("until", until); err != nil {
			return store.RecordFilter{}, err
		}
	}
	return f, nil
}

func parseFilterTime(flagName, value string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid --%s %q: use RFC 3339, such as 2026-11-23T08:10:00Z", flagName, value)
	}
	return t, nil
}

// runMessage runs one command of the message subcommand and returns the exit code.
func runMessage(ctx context.Context, cmd string, flags *cmdline.Flags, args []string, stdout, stderr io.Writer) int {
	db := flags.String("db", config.Default().DBPath, "SQLite database file")
	var user, scope, scopeID, since, until, state *string
	var details *bool
	var limit *int
	var before *int64
	if cmd == "list" {
		user, scope, scopeID, since, until = addFilterFlags(flags)
		state = flags.String("state", "", "keep messages with a delivery in this state: queued, delivered, acked or expired")
		details = flags.Bool("details", false, "print one line per recipient under each message")
		limit = flags.Int("limit", 100, "most messages to print")
		before = flags.Int64("before-id", 0, "print only messages whose ID is smaller than this")
	}
	pos, code, ok := flags.Parse(args, stdout, stderr)
	if !ok {
		return code
	}
	var err error
	var id int64
	var filter store.RecordFilter
	var beforeID int64
	if cmd == "list" {
		if len(pos) != 0 {
			return flags.Fail(stderr, "takes no argument")
		}
		filter, err = filterFromFlags(flags, *user, *scope, *scopeID, *since, *until)
		if err != nil {
			return flags.Fail(stderr, "%v", err)
		}
		var stateSet, beforeSet bool
		flags.Visit(func(fl *flag.Flag) {
			switch fl.Name {
			case "state":
				stateSet = true
			case "before-id":
				beforeSet = true
			}
		})
		if stateSet && !slices.Contains(store.DeliveryStates, *state) {
			return flags.Fail(stderr, "unknown --state %q: use queued, delivered, acked or expired", *state)
		}
		if *limit < 1 {
			return flags.Fail(stderr, "--limit must be at least 1")
		}
		if beforeSet && *before < 1 {
			return flags.Fail(stderr, "--before-id must be a positive message ID")
		}
		if beforeSet {
			beforeID = *before
		}
	} else {
		if len(pos) == 1 {
			id, err = strconv.ParseInt(pos[0], 10, 64)
		}
		if len(pos) != 1 || err != nil || id < 1 {
			return flags.Fail(stderr, "takes one message ID (a positive number, as message list shows it)")
		}
	}
	st, code := openExisting(ctx, flags, *db, stderr)
	if st == nil {
		return code
	}
	defer st.Close()
	if cmd == "list" {
		q := store.MessageQuery{Filter: filter, Limit: *limit, BeforeID: beforeID, Details: *details}
		if state != nil {
			q.State = *state
		}
		msgs, err := st.ListMessages(ctx, q)
		if err != nil {
			fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
			return exitFail
		}
		if err := writeMessageList(stdout, msgs, *details); err != nil {
			fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
			return exitFail
		}
		return exitOK
	}
	m, err := st.MessageAdmin(ctx, id)
	if err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp: %v\n", err)
		return exitFail
	}
	writeMessageShow(stdout, m)
	return exitOK
}

// writeMessageList prints a header line and one line per message in columns aligned with
// spaces (see table), with the recipient lines under each message when details is set.
func writeMessageList(stdout io.Writer, msgs []store.AdminMessage, details bool) error {
	tw := newTable(stdout)
	fmt.Fprintln(tw, "ID\tSENT\tFROM\tTO\tSCOPE\tSCOPE_ID\tQUEUED\tDELIVERED\tACKED\tEXPIRED")
	for _, m := range msgs {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\n",
			m.ID, formatStamp(m.SentAt), messageAddress(m.FromUser, m.FromName), messageTo(m),
			m.Scope.Kind, orDash(m.Scope.ID), m.Queued, m.Delivered, m.Acked, m.Expired)
		if details {
			// The recipient lines start with a tab: the table indents them to the second column.
			writeRecipients(tw, m.Deliveries)
		}
	}
	return tw.Flush()
}

func writeMessageShow(stdout io.Writer, m store.AdminMessage) {
	fmt.Fprintf(stdout, "ID: %d\n", m.ID)
	fmt.Fprintf(stdout, "From: %s\n", messageAddress(m.FromUser, m.FromName))
	fmt.Fprintf(stdout, "To: %s\n", messageTo(m))
	fmt.Fprintf(stdout, "Scope: %s %s\n", m.Scope.Kind, m.Scope.ID)
	fmt.Fprintf(stdout, "Sent: %s\n", formatStamp(m.SentAt))
	if len(m.Deliveries) == 0 {
		fmt.Fprintln(stdout, "Deliveries: none")
	} else {
		fmt.Fprintln(stdout, "Deliveries:")
		writeRecipients(stdout, m.Deliveries)
	}
	fmt.Fprintln(stdout)
	writeBody(stdout, m.Body)
}

func writeRecipients(stdout io.Writer, rs []store.AdminRecipient) {
	for _, r := range rs {
		fmt.Fprintf(stdout, "\t%s\t%s\t%s\n", messageAddress(r.User, r.Name), r.State, formatStamp(r.At))
	}
}

func messageAddress(user, name string) string { return user + "/" + name }

func messageTo(m store.AdminMessage) string {
	if m.Room != "" {
		return m.Room
	}
	return messageAddress(m.ToUser, m.ToName)
}

// formatStamp prints a UTC time as RFC 3339 with whole seconds, as session list and the
// export do. A stored fraction of a second is not shown. A filter can still name that
// instant: the bound is parsed as an RFC 3339 time (a fraction is allowed) and compared
// with the stored millisecond.
func formatStamp(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.UTC().Format(time.RFC3339)
}

func writeBody(w io.Writer, body string) {
	fmt.Fprint(w, body)
	if body == "" || !strings.HasSuffix(body, "\n") {
		fmt.Fprintln(w)
	}
}

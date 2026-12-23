package main

import (
	"context"
	"fmt"
	"io"

	"github.com/hondarer/agents-watercooler-mcp/internal/cmdline"
	"github.com/hondarer/agents-watercooler-mcp/internal/config"
	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

func backupCommand(ctx context.Context) cmdline.Command {
	return cmdline.Command{
		Name:    "backup",
		Args:    "--db FILE --out FILE",
		Summary: "save a verified SQLite snapshot",
		Details: "It neither stops the server nor migrates the source.",
		Run:     runner(ctx, "backup", runBackup),
	}
}

func runBackup(ctx context.Context, _ string, flags *cmdline.Flags, args []string, stdout, stderr io.Writer) int {
	db := flags.String("db", "", "existing agents-watercooler-mcp database (required)")
	out := flags.String("out", "", "new file in an existing directory (required; never overwritten)")
	pos, code, ok := flags.Parse(args, stdout, stderr)
	switch {
	case !ok:
		return code
	case len(pos) != 0:
		return flags.Fail(stderr, "takes no argument (got %q)", pos[0])
	case *db == "" || *out == "":
		return flags.Fail(stderr, "needs --db FILE and --out FILE")
	}
	if err := config.CheckDBPath(*db); err != nil {
		return flags.Fail(stderr, "%v", err)
	}
	if err := store.Backup(ctx, *db, *out); err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp backup: %v\n", err)
		return exitFail
	}
	fmt.Fprintln(stdout, "Backup verified:", *out)
	return exitOK
}

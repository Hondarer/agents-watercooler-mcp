package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/hondarer/agents-watercooler-mcp/internal/store"
)

func runBackup(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("agents-watercooler-mcp backup", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: agents-watercooler-mcp backup --db FILE --out FILE")
		fmt.Fprintln(stderr, "Save a verified SQLite snapshot without stopping the server or migrating the source.")
		flags.PrintDefaults()
	}
	db := flags.String("db", "", "existing agents-watercooler-mcp database (required)")
	out := flags.String("out", "", "new file in an existing directory (required; never overwritten)")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return exitOK
	} else if err != nil {
		return exitUsage
	}
	if flags.NArg() != 0 || *db == "" || *out == "" {
		flags.Usage()
		return exitUsage
	}
	if err := store.Backup(ctx, *db, *out); err != nil {
		fmt.Fprintf(stderr, "agents-watercooler-mcp backup: %v\n", err)
		return exitFail
	}
	fmt.Fprintln(stdout, "Backup verified:", *out)
	return exitOK
}

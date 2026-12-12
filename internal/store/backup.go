package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"modernc.org/sqlite"
)

// Backup saves a committed snapshot without opening the source for migration.
// Publish only a closed, verified database, never a partial or overwritten file.
func Backup(ctx context.Context, source, out string) error {
	info, err := os.Stat(source)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("source must be a regular database file")
	}
	if err := unusedBackupPath(out); err != nil {
		return err
	}

	dir, err := os.MkdirTemp(filepath.Dir(out), ".watercooler-backup-")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "snapshot.db")
	defer func() {
		for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
			_ = os.Remove(tmp + suffix)
		}
		_ = os.Remove(dir)
	}()
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := copySnapshot(ctx, source, tmp); err != nil {
		return fmt.Errorf("copy database: %w", err)
	}
	if err := verifySnapshot(ctx, tmp); err != nil {
		return fmt.Errorf("verify backup: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := unusedBackupPath(out); err != nil {
		return err
	}
	// Unlike Rename, Link fails atomically if a concurrent writer wins.
	return os.Link(tmp, out)
}

func unusedBackupPath(out string) error {
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if strings.HasSuffix(strings.ToLower(out), suffix) {
			return errors.New("output must not be a SQLite sidecar")
		}
	}
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(out + suffix); err == nil {
			return fmt.Errorf("output or SQLite sidecar already exists: %s", out+suffix)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// Use file URIs so mode=ro is enforced by SQLite even if the source disappears.
func snapshotURI(path, mode string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	abs = filepath.ToSlash(abs)
	if !strings.HasPrefix(abs, "/") {
		abs = "/" + abs
	}
	u := url.URL{Scheme: "file", Path: abs, RawQuery: "mode=" + mode}
	return u.String(), nil
}

func copySnapshot(ctx context.Context, source, tmp string) error {
	srcURI, err := snapshotURI(source, "ro")
	if err != nil {
		return err
	}
	dstURI, err := snapshotURI(tmp, "rw")
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", srcURI)
	if err != nil {
		return err
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// Pin the read snapshot across steps even if other sessions keep writing.
	if _, err := conn.ExecContext(ctx, "BEGIN"); err != nil {
		return err
	}
	defer conn.ExecContext(context.Background(), "ROLLBACK")
	return conn.Raw(func(raw any) (err error) {
		driver, ok := raw.(interface {
			NewBackup(string) (*sqlite.Backup, error)
		})
		if !ok {
			return errors.New("SQLite driver does not support online backup")
		}
		b, err := driver.NewBackup(dstURI)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, b.Finish()) }()
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			more, err := b.Step(128)
			if err != nil || !more {
				return err
			}
		}
	})
}

func verifySnapshot(ctx context.Context, path string) (err error) {
	uri, err := snapshotURI(path, "rw")
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	db.SetMaxOpenConns(1)
	// The destination must be usable without its WAL or shared memory file.
	var mode string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=DELETE").Scan(&mode); err != nil {
		return err
	}
	if mode != "delete" {
		return errors.New("could not make a standalone database")
	}
	v, err := schemaVersion(ctx, db)
	if err != nil {
		return err
	}
	ms, err := loadMigrations(schemaFS)
	if err != nil {
		return err
	}
	latest := ms[len(ms)-1].version
	if v < minSupportedSchemaVersion || v > latest {
		return fmt.Errorf("unsupported schema version %d (supported: %d to %d)", v, minSupportedSchemaVersion, latest)
	}
	// Build the expected layout in memory, never by migrating either file.
	ref, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return err
	}
	defer ref.Close()
	ref.SetMaxOpenConns(1)
	if err := (&Store{db: ref}).applyMigrations(ctx, ms[:v-minSupportedSchemaVersion+1]); err != nil {
		return err
	}
	want, err := tableLayout(ctx, ref)
	if err != nil {
		return err
	}
	got, err := tableLayout(ctx, db)
	if err != nil {
		return err
	}
	if !slices.Equal(got, want) {
		return errors.New("not an agents-watercooler-mcp database")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "PRAGMA integrity_check")
	if err != nil {
		return err
	}
	defer rows.Close()
	var result string
	if !rows.Next() || rows.Scan(&result) != nil || result != "ok" || rows.Next() {
		return errors.New("database integrity check failed")
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := checkForeignKeys(ctx, tx); err != nil {
		return errors.New("database foreign key check failed")
	}
	return nil
}

type backupColumn struct {
	table, name, kind string
	required, pk      int
}

func tableLayout(ctx context.Context, db *sql.DB) ([]backupColumn, error) {
	rows, err := db.QueryContext(ctx, `SELECT t.name,c.name,c.type,c."notnull",c.pk
 FROM sqlite_schema AS t JOIN pragma_table_info(t.name) AS c
 WHERE t.type='table' AND t.name NOT GLOB 'sqlite_*'
 ORDER BY t.name,c.cid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var layout []backupColumn
	for rows.Next() {
		var c backupColumn
		if err := rows.Scan(&c.table, &c.name, &c.kind, &c.required, &c.pk); err != nil {
			return nil, err
		}
		layout = append(layout, c)
	}
	return layout, rows.Err()
}

package store

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupLive(t *testing.T) {
	ctx := t.Context()
	dir := filepath.Join(t.TempDir(), "保存 #100%")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(dir, "source.db")
	out := filepath.Join(dir, "snapshot.db")
	s := open(t, src)
	u, err := s.EnsureLocalUser(ctx)
	if err != nil {
		t.Fatal(err)
	}
	a := join(t, s, u.ID, "a")
	join(t, s, u.ID, "b")
	if _, err := s.db.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		t.Fatal(err)
	}
	if _, err := sendTo(s, a, ScopeUser, LocalUser, "b", "committed"); err != nil {
		t.Fatal(err)
	}
	createMemory(t, s, a, "user", "snapshot memory", "backup")
	if st, err := os.Stat(src + "-wal"); err != nil || st.Size() == 0 {
		t.Fatal("expected uncheckpointed WAL")
	}
	tx, err := s.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("UPDATE messages SET body='pending'"); err != nil {
		t.Fatal(err)
	}
	if err := Backup(ctx, src, out); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	join(t, s, u.ID, "later")

	// Move only the database. Do not run migrations before checking the copy.
	path := filepath.Join(t.TempDir(), "restored.db")
	if err := os.Rename(out, path); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for q, want := range map[string]string{
		"SELECT name FROM users":        LocalUser,
		"SELECT count(*) FROM sessions": "2",
		"SELECT body FROM messages":     "committed",
		"SELECT body FROM memories":     "snapshot memory",
		"SELECT count(*) FROM memories_fts WHERE memories_fts MATCH 'snapshot'": "1",
	} {
		var got string
		if err := db.QueryRow(q).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: %q want %q (%v)", q, got, want, err)
		}
	}
}

func TestBackupVersions(t *testing.T) {
	ms, err := loadScripts(schemaFS, 0)
	if err != nil {
		t.Fatal(err)
	}
	for v := 1; v <= len(ms); v++ {
		t.Run(fmt.Sprint(v), func(t *testing.T) {
			dir := t.TempDir()
			src, out := filepath.Join(dir, "src"), filepath.Join(dir, "out")
			s, err := openUnmigrated(src)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.applyMigrations(t.Context(), ms[:v]); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			before := readBackupFile(t, src)
			if v < minSupportedSchemaVersion {
				if err := Backup(t.Context(), src, out); err == nil || !strings.Contains(err.Error(), "unsupported schema") {
					t.Fatalf("backup: %v", err)
				}
				if _, err := os.Stat(out); !os.IsNotExist(err) {
					t.Fatal("published unsupported version")
				}
				if db, err := Open(t.Context(), src); err == nil {
					db.Close()
					t.Fatal("opened unsupported version")
				} else if !strings.Contains(err.Error(), "minimum supported") {
					t.Fatal(err)
				}
				if !bytes.Equal(readBackupFile(t, src), before) {
					t.Fatal("source changed")
				}
				return
			}
			if err := Backup(t.Context(), src, out); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(readBackupFile(t, src), before) {
				t.Fatal("source changed")
			}
			db, err := sql.Open("sqlite", out)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if got, err := schemaVersion(t.Context(), db); err != nil || got != v {
				t.Fatalf("version %d want %d: %v", got, v, err)
			}
		})
	}
}

func readBackupFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBackupRejectsInvalidSource(t *testing.T) {
	for _, tc := range []struct{ name, setup, match string }{
		{"missing", "", ""},
		{"corrupt", "", ""},
		{"empty", "PRAGMA user_version=0", "unsupported schema"},
		{"future", "PRAGMA user_version=9999", "unsupported schema"},
		{"other", "CREATE TABLE unrelated(id INTEGER); PRAGMA user_version=11", "not an agents"},
		{"foreign", "PRAGMA foreign_keys=OFF; UPDATE sessions SET user_id=999", "foreign key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src, out := filepath.Join(dir, "source"), filepath.Join(dir, "copy")
			switch tc.name {
			case "missing":
			case "corrupt":
				if err := os.WriteFile(src, []byte("broken"), 0600); err != nil {
					t.Fatal(err)
				}
			default:
				if tc.name == "foreign" {
					s := open(t, src)
					u, err := s.EnsureLocalUser(t.Context())
					if err != nil {
						t.Fatal(err)
					}
					join(t, s, u.ID, "a")
					if err := s.Close(); err != nil {
						t.Fatal(err)
					}
				}
				db, err := sql.Open("sqlite", src)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := db.Exec(tc.setup); err != nil {
					t.Fatal(err)
				}
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			err := Backup(t.Context(), src, out)
			if err == nil || !strings.Contains(err.Error(), tc.match) {
				t.Fatalf("unexpected result: %v", err)
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatal("invalid backup published")
			}
			if tc.name == "missing" {
				if _, err := os.Stat(src); !os.IsNotExist(err) {
					t.Fatal("created input")
				}
			}
		})
	}
}

func TestBackupOutput(t *testing.T) {
	dir := t.TempDir()
	src, out := filepath.Join(dir, "src"), filepath.Join(dir, "dst")
	open(t, src)
	missing := filepath.Join(dir, "missing")
	if err := os.WriteFile(out+"-wal", []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{src, dir, filepath.Join(missing, "out"), out, src + "-journal"} {
		if err := Backup(t.Context(), src, path); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("created parent")
	}
	if string(readBackupFile(t, out+"-wal")) != "keep" {
		t.Fatal("sidecar changed")
	}
	path := filepath.Join(dir, "winner")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Backup(ctx, src, path); err == nil {
		t.Fatal("accepted canceled backup")
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- Backup(t.Context(), src, path) }()
	}
	a, b := <-results, <-results
	if (a == nil) == (b == nil) {
		t.Fatalf("want one winner: %v %v", a, b)
	}
	before := readBackupFile(t, path)
	if err := Backup(t.Context(), src, path); err == nil || !bytes.Equal(before, readBackupFile(t, path)) {
		t.Fatal("overwrote destination")
	}
	if matches, err := filepath.Glob(filepath.Join(dir, ".watercooler-backup-*")); err != nil || len(matches) > 0 {
		t.Fatalf("temporary files: %v %v", matches, err)
	}
}

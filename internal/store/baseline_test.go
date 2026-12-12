package store

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Only historical tests may replay retired migrations.
func openHistorical(t *testing.T, path string, ms []migration) *Store {
	t.Helper()
	s, err := openUnmigrated(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.applyMigrations(t.Context(), ms); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestBaselineMatchesReleasedSchema(t *testing.T) {
	history, err := loadScripts(schemaFS, 0)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := loadMigrations(schemaFS)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "released.db")
	old := openHistorical(t, src, history[:minSupportedSchemaVersion])
	direct := openHistorical(t, filepath.Join(dir, "direct.db"), plan[:1])
	for _, query := range []string{
		"SELECT type,name,tbl_name,sql FROM sqlite_schema ORDER BY type,name",
		"SELECT id,scope,user_id,name,created_at>0 FROM rooms",
		"SELECT name,seq FROM sqlite_sequence ORDER BY name",
	} {
		read := func(s *Store) []string {
			rows, err := s.db.Query(query)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			cols, err := rows.Columns()
			if err != nil {
				t.Fatal(err)
			}
			var result []string
			for rows.Next() {
				v := make([]any, len(cols))
				ptr := make([]any, len(cols))
				for i := range v {
					ptr[i] = &v[i]
				}
				if err := rows.Scan(ptr...); err != nil {
					t.Fatal(err)
				}
				result = append(result, strings.NewReplacer(" ,", ",", " )", ")").Replace(strings.Join(strings.Fields(fmt.Sprint(v)), " ")))
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			return result
		}
		want, got := read(old), read(direct)
		if !slices.Equal(got, want) {
			for i, row := range want {
				if i >= len(got) {
					t.Fatalf("missing %s", row)
				}
				if got[i] != row {
					t.Fatalf("got %s; want %s", got[i], row)
				}
			}
			t.Fatalf("extra rows: %v", got[len(want):])
		}
	}
	ctx := t.Context()
	u, err := old.EnsureLocalUser(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := open(t, src)
	out := filepath.Join(dir, "copy.db")
	if err := Backup(ctx, src, out); err != nil {
		t.Fatal(err)
	}
	for _, s := range []*Store{reopened, open(t, out)} {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM users WHERE id=?", u.ID).Scan(&n); err != nil || n != 1 {
			t.Fatalf("user count %d: %v", n, err)
		}
		if err := s.db.QueryRow("SELECT count(*) FROM rooms WHERE scope='shared' AND name='watercooler'").Scan(&n); err != nil || n != 1 {
			t.Fatalf("room count %d: %v", n, err)
		}
	}
}

func TestUpgradeAfterBaseline(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "db"))
	plan, err := loadMigrations(schemaFS)
	if err != nil {
		t.Fatal(err)
	}
	next := latestVersion(t) + 1
	plan = append(plan, migration{version: next, name: "next.sql", sql: "CREATE TABLE extra(id INTEGER PRIMARY KEY)"})
	for range 2 {
		if err := s.applyMigrations(t.Context(), plan); err != nil {
			t.Fatal(err)
		}
		if v, err := s.SchemaVersion(t.Context()); err != nil || v != next {
			t.Fatalf("version %d: %v", v, err)
		}
	}
}

func TestRejectOccupiedVersionZero(t *testing.T) {
	path := filepath.Join(t.TempDir(), "other")
	s, err := openUnmigrated(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("CREATE TABLE existing(id INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if db, err := Open(t.Context(), path); err == nil {
		db.Close()
		t.Fatal("initialized occupied database")
	} else if !strings.Contains(err.Error(), "nonempty") {
		t.Fatal(err)
	}
}

package store

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// The board and the CLI open a new db at once: migrations must not apply twice.
func TestConcurrentOpenMigratesOnce(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "tq.db")
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := Open(db, filepath.Join(dir, "changed"))
			if err != nil {
				errs <- err
				return
			}
			s.Close()
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

// A db of any past version upgrades to the current one with data intact and new columns at defaults.
func TestMigrateFromEveryVersion(t *testing.T) {
	for v := 1; v < len(migrations); v++ {
		t.Run(fmt.Sprintf("v%d", v), func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "tq.db")
			old, err := sql.Open("sqlite", "file:"+path)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range migrations[:v] {
				if _, err := old.Exec(m); err != nil {
					t.Fatal(err)
				}
			}
			stmts := []string{
				fmt.Sprintf("PRAGMA user_version = %d", v),
				`INSERT INTO tasks (local_key, ticket, title, profile, status, rank, last_activity, created_at, updated_at)
				 VALUES ('L-9', 'PROJ-1', 'Task', 'work', 'done', 1, '2026-12-01T10:00:00Z', '2026-12-01T10:00:00Z', '2026-12-01T10:00:00Z')`,
			}
			if v >= 6 {
				stmts = append(stmts, `UPDATE task_counters SET last_number = 9 WHERE prefix = 'L'`)
			}
			for _, q := range stmts {
				if _, err := old.Exec(q); err != nil {
					t.Fatal(err)
				}
			}
			old.Close()

			s, err := Open(path, filepath.Join(dir, "changed"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if got := userVersion(t, s); got != len(migrations) {
				t.Fatalf("version %d, expected %d", got, len(migrations))
			}
			var task Task
			if err := s.Read(context.Background(), func(tx *Tx) error {
				task, err = tx.TaskByRef("PROJ-1")
				return err
			}); err != nil {
				t.Fatal(err)
			}
			if err := s.Write(context.Background(), func(tx *Tx) error {
				for prefix, want := range map[string]string{"L": "L-10", "TASK": "TASK-1"} {
					next, err := tx.InsertTask("Next", "", "work", prefix)
					if err != nil {
						return err
					}
					if next.LocalKey != want {
						return fmt.Errorf("unexpected key %s", next.LocalKey)
					}
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if task.Archived || task.Status != "done" || task.LocalKey != "L-9" || task.Title != "Task" || task.Profile != "work" || task.Dir != "" || task.SessionTerminal != "" || task.TicketStatus != "" {
				t.Fatalf("task after migration: %+v", task)
			}
		})
	}
}

// Reopening a fresh db applies no migrations.
func TestReopenIsNoop(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tq.db")
	for range 2 {
		s, err := Open(path, filepath.Join(dir, "changed"))
		if err != nil {
			t.Fatal(err)
		}
		if got := userVersion(t, s); got != len(migrations) {
			t.Fatalf("version %d, expected %d", got, len(migrations))
		}
		s.Close()
	}
}

var update = flag.Bool("update", false, "rewrite testdata/schema.golden")

// A fresh db's schema matches testdata/schema.golden so a refactoring cannot change it unnoticed.
// An intended change is a new migration plus go test ./internal/store -run TestSchema -update.
func TestSchemaGolden(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "tq.db"), filepath.Join(t.TempDir(), "changed"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rows, err := s.db.Query(`SELECT sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY type, name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var q string
		if err := rows.Scan(&q); err != nil {
			t.Fatal(err)
		}
		b.WriteString(q + ";\n\n")
	}
	golden := filepath.Join("testdata", "schema.golden")
	if *update {
		os.MkdirAll("testdata", 0o755)
		if err := os.WriteFile(golden, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v — create it: go test ./internal/store -run TestSchemaGolden -update", err)
	}
	if b.String() != string(want) {
		t.Fatalf("schema differs from %s:\n%s", golden, b.String())
	}
}

func userVersion(t *testing.T, s *Store) int {
	t.Helper()
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestProjectMigrationKeepsProfiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(migrations[0] + `
 PRAGMA user_version=1;
 INSERT INTO tasks(id,local_key,title,profile,rank,last_activity,created_at,updated_at)
 VALUES(1,'L-1','One','personal',1,'','',''),(2,'L-2','Two','example',2,'','','');`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := Open(path, filepath.Join(dir, "changed"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.Read(context.Background(), func(tx *Tx) error {
		tasks, err := tx.Tasks(true)
		if err != nil {
			return err
		}
		if len(tasks) != 2 || tasks[0].Project != "" || tasks[1].Project != "example" || tasks[1].Profile != "example" {
			t.Fatalf("migration: %+v", tasks)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentPrefixAllocation(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "tq.db"), "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Go(func() {
			if err := s.Write(t.Context(), func(tx *Tx) error {
				_, err := tx.InsertTask(fmt.Sprint(i), "", "work", "MCP")
				return err
			}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if err := s.Read(t.Context(), func(tx *Tx) error {
		for i := 1; i <= 12; i++ {
			if _, err := tx.TaskByRef(fmt.Sprintf("MCP-%d", i)); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

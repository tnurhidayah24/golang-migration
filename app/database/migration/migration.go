package migration

import (
	"embed"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"io"
)

//go:embed table/*.sql view/*.sql
var files embed.FS

type step struct {
	name string
	up   []string
	down string
}

// Append only. The baseline also adopts pre-versioning installations.
var steps = []step{
	{"baseline", []string{"table/001_baseline.up.sql", "view/001_testing.sql"}, ""},
	{"testing_type", []string{"table/002_testing_type.up.sql"}, "table/002_testing_type.down.sql"},
	// generate:steps
}

func execute(tx *gorm.DB, path string) error {
	b, err := files.ReadFile(path)
	if err != nil {
		return err
	}
	if err := tx.Exec(string(b)).Error; err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func Run(db *gorm.DB, command string, out io.Writer) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(70702001)").Error; err != nil {
			return err
		}
		var exists bool
		if err := tx.Raw("SELECT to_regclass('public.golang_migrations') IS NOT NULL").Scan(&exists).Error; err != nil {
			return err
		}
		if !exists && command == "up" {
			if err := tx.Exec("CREATE TABLE public.golang_migrations (version integer PRIMARY KEY, name text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())").Error; err != nil {
				return err
			}
			exists = true
		}
		var history []struct {
			Version int
			Name    string
		}
		if exists {
			if err := tx.Raw("SELECT version,name FROM public.golang_migrations ORDER BY version").Scan(&history).Error; err != nil {
				return err
			}
		}
		for i, row := range history {
			if i >= len(steps) || row.Version != i+1 || row.Name != steps[i].name {
				return errors.New("migration history does not match this build")
			}
		}
		n := len(history)
		switch command {
		case "status":
			for i, s := range steps {
				state := "pending"
				if i < n {
					state = "applied"
				}
				fmt.Fprintf(out, "%03d %s %s\n", i+1, s.name, state)
			}
		case "check":
			if n != len(steps) {
				return errors.New("pending migrations: run migrate up")
			}
		case "down":
			if n == 0 || steps[n-1].down == "" {
				return errors.New("baseline rollback disabled to preserve existing data")
			}
			if err := execute(tx, steps[n-1].down); err != nil {
				return err
			}
			return tx.Exec("DELETE FROM public.golang_migrations WHERE version=?", n).Error
		case "up":
			for i := n; i < len(steps); i++ {
				for _, path := range steps[i].up {
					if err := execute(tx, path); err != nil {
						return err
					}
				}
				if err := tx.Exec("INSERT INTO public.golang_migrations(version,name) VALUES (?,?)", i+1, steps[i].name).Error; err != nil {
					return err
				}
			}
		default:
			return errors.New("usage: migrate up | down | status")
		}
		return nil
	})
}

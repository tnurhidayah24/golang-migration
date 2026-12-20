package migration

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"

	"gorm.io/gorm"
)

// ValidateFiles checks the embedded plan without opening a database.
func ValidateFiles() error {
	_, err := discover(files)
	return err
}

func Run(db *gorm.DB, command string, out io.Writer) error {
	plan, err := discover(files)
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	return run(pool, plan, command, out)
}

func run(pool *sql.DB, plan []step, command string, out io.Writer) (err error) {
	ctx := context.Background()
	conn, err := pool.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// Pin the same session across commits. Never return a locked connection to the pool.
	discard := func() { _ = conn.Raw(func(any) error { return driver.ErrBadConn }) }
	if _, err = conn.ExecContext(ctx, "SELECT pg_advisory_lock(70702001)"); err != nil {
		discard()
		return err
	}
	defer func() {
		var released bool
		e := conn.QueryRowContext(ctx, "SELECT pg_advisory_unlock(70702001)").Scan(&released)
		if e != nil || !released {
			discard()
			err = errors.Join(err, errors.New("migration lock release failed"), e)
		}
	}()
	n, modern, err := history(ctx, conn, plan)
	if err != nil {
		return err
	}
	switch command {
	case "status", "dry-run", "validate":
		if !modern {
			fmt.Fprintln(out, "History initialization/upgrade pending (migrate up)")
		}
		for i, s := range plan {
			state := "pending"
			if i < n {
				state = "applied"
			}
			if command == "status" {
				fmt.Fprintf(out, "%03d %s %s %s\n", s.version, s.module, s.name, state)
			}
			if command == "dry-run" && i >= n {
				for _, p := range s.up {
					b, err := files.ReadFile(p)
					if err != nil {
						return err
					}
					fmt.Fprintf(out, "-- %s\n%s\n", p, b)
				}
			}
		}
		if command == "validate" {
			fmt.Fprintf(out, "Valid migrations: %d applied, %d pending\n", n, len(plan)-n)
		}
	case "check":
		if !modern || n != len(plan) {
			return errors.New("pending migrations or history upgrade: run migrate up")
		}
	case "down":
		if n == 0 || plan[n-1].down == "" {
			return errors.New("baseline rollback disabled to preserve existing data")
		}
		return execute(ctx, conn, plan[n-1], true)
	case "up":
		if !modern {
			if err := upgrade(ctx, conn, plan[:n]); err != nil {
				return err
			}
		}
		for _, s := range plan[n:] {
			if err := execute(ctx, conn, s, false); err != nil {
				return err
			}
		}
	default:
		return errors.New("usage: migrate up | down | status | validate | dry-run | check")
	}
	return nil
}

func history(ctx context.Context, conn *sql.Conn, plan []step) (int, bool, error) {
	var exists, modern bool
	err := conn.QueryRowContext(ctx, `SELECT to_regclass('public.golang_migrations') IS NOT NULL,
 EXISTS(SELECT 1 FROM pg_attribute WHERE attrelid=to_regclass('public.golang_migrations') AND attname='checksum' AND NOT attisdropped)`).Scan(&exists, &modern)
	if err != nil || !exists {
		return 0, false, err
	}
	query := "SELECT version,name,'legacy','' FROM public.golang_migrations"
	if modern {
		query = "SELECT version,name,module,checksum FROM public.golang_migrations"
	}
	rows, err := conn.QueryContext(ctx, query+" ORDER BY version")
	if err != nil {
		return 0, false, err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var s step
		if err := rows.Scan(&s.version, &s.name, &s.module, &s.checksum); err != nil {
			return 0, false, err
		}
		if n >= len(plan) || s.version != plan[n].version || s.module != plan[n].module || s.name != plan[n].name || (!modern && n >= 2) {
			return 0, false, fmt.Errorf("migration history diverged at %d (%s), check missing or out-of-order versions", s.version, s.name)
		}
		if modern && s.checksum != plan[n].checksum {
			return 0, false, fmt.Errorf("checksum mismatch at %d (%s)", s.version, s.name)
		}
		n++
	}
	return n, modern, rows.Err()
}

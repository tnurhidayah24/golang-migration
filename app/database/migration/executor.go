package migration

import (
	"context"
	"database/sql"
	"fmt"
)

func upgrade(ctx context.Context, conn *sql.Conn, applied []step) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS public.golang_migrations (
 version bigint PRIMARY KEY, name text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now());
 ALTER TABLE public.golang_migrations ALTER COLUMN version TYPE bigint,
 ADD COLUMN module text, ADD COLUMN checksum text;`); err != nil {
		return err
	}
	for _, s := range applied {
		if _, err := tx.ExecContext(ctx, "UPDATE public.golang_migrations SET module=$1,checksum=$2 WHERE version=$3", s.module, s.checksum, s.version); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "ALTER TABLE public.golang_migrations ALTER COLUMN module SET NOT NULL, ALTER COLUMN checksum SET NOT NULL"); err != nil {
		return err
	}
	return tx.Commit()
}

// Each version and its history record succeed or roll back together.
func execute(ctx context.Context, conn *sql.Conn, s step, down bool) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	paths := s.up
	if down {
		paths = []string{s.down}
	}
	for _, p := range paths {
		b, err := files.ReadFile(p)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(b)); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
	}
	if down {
		_, err = tx.ExecContext(ctx, "DELETE FROM public.golang_migrations WHERE version=$1", s.version)
	} else {
		_, err = tx.ExecContext(ctx, "INSERT INTO public.golang_migrations(version,module,name,checksum) VALUES ($1,$2,$3,$4)", s.version, s.module, s.name, s.checksum)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

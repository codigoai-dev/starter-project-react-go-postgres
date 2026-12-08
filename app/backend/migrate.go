// npm run migrate. Runs plain SQL once each: core migrations, then every feature's backend/db/migrations/*.sql
// (required features first), then every backend/db/seed.sql. Applied files are recorded in schema_migrations.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"project/core/backend/db"
)

type script struct{ id, file string }

type manifest struct {
	Requires []string `json:"requires"`
	Replaces string   `json:"replaces"`
}

func scripts() ([]script, error) {
	folders, err := os.ReadDir("features")
	if err != nil {
		return nil, err
	}
	all := map[string]manifest{}
	var ids []string
	for _, folder := range folders {
		file := filepath.Join("features", folder.Name(), "manifest.json")
		text, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var found manifest
		if err := json.Unmarshal(text, &found); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		all[folder.Name()] = found
		ids = append(ids, folder.Name())
	}
	var ordered []string
	seen := map[string]bool{}
	var visit func(string)
	visit = func(id string) {
		found, exists := all[id]
		if !exists || seen[id] {
			return
		}
		seen[id] = true
		for _, need := range found.Requires {
			visit(need)
		}
		visit(found.Replaces)
		ordered = append(ordered, id)
	}
	for _, id := range ids {
		visit(id)
	}

	list := migrations("core", "core")
	list = seed(list, "core", "core")
	for _, id := range ordered {
		list = append(list, migrations(id, filepath.Join("features", id))...)
	}
	for _, id := range ordered {
		list = seed(list, id, filepath.Join("features", id))
	}
	return list, nil
}

func migrations(id, folder string) (list []script) {
	files, _ := filepath.Glob(filepath.Join(folder, "backend/db/migrations/*.sql"))
	slices.Sort(files)
	for _, file := range files {
		list = append(list, script{id + "/" + strings.TrimSuffix(filepath.Base(file), ".sql"), file})
	}
	return list
}

func seed(list []script, id, folder string) []script {
	file := filepath.Join(folder, "backend/db/seed.sql")
	if _, err := fs.Stat(os.DirFS("."), filepath.ToSlash(file)); err == nil {
		list = append(list, script{id + "/seed", file})
	}
	return list
}

func migrate() error {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, db.URL())
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	// A second run waits here until the first finishes. Released when the connection closes.
	if _, err := conn.Exec(ctx, "select pg_advisory_lock(hashtext('migrate'))"); err != nil {
		return err
	}
	if _, err := conn.Exec(ctx, "create table if not exists schema_migrations (id text primary key, applied_at timestamptz not null default now())"); err != nil {
		return err
	}
	rows, err := conn.Query(ctx, "select id from schema_migrations")
	if err != nil {
		return err
	}
	applied, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	list, err := scripts()
	if err != nil {
		return err
	}
	count := 0
	for _, next := range list {
		if slices.Contains(applied, next.id) {
			continue
		}
		text, err := os.ReadFile(next.file)
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(text)); err != nil { // no arguments: several statements are allowed
				return err
			}
			_, err := tx.Exec(ctx, "insert into schema_migrations (id) values ($1)", next.id)
			return err
		})
		if err != nil {
			return fmt.Errorf("%s failed: %w", next.id, err)
		}
		fmt.Println("applied " + next.id)
		count++
	}
	if count == 0 {
		fmt.Println("Up to date.")
	} else {
		fmt.Printf("Done: %d applied.\n", count)
	}
	return nil
}

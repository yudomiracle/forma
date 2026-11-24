package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SQL-файлы из папки migrations вшиваются в программу при сборке,
// поэтому в Docker-образ их отдельно копировать не нужно.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// baseline нужен для баз, где миграции раньше применяли вручную:
// если таблица уже есть, считаем соответствующую миграцию примененной.
var baseline = map[string]string{
	"001_init.sql":       "public.admin_users",
	"002_categories.sql": "public.categories",
}

// Номер блокировки: два сервера, стартующие одновременно, не будут
// применять миграции одновременно.
const migrationLockID = 727274

func runStartupMigrations(ctx context.Context, db *pgxpool.Pool, directURL string) error {
	if directURL == "" {
		return runMigrations(ctx, db)
	}
	// Сессионная блокировка миграций требует прямого подключения к PostgreSQL.
	directDB, err := connectDB(ctx, directURL)
	if err != nil {
		return fmt.Errorf("direct migration connection: %w", err)
	}
	defer directDB.Close()
	return runMigrations(ctx, directDB)
}

// runMigrations применяет по порядку все еще не примененные файлы из migrations/.
// Каждая миграция выполняется в транзакции: либо применилась целиком, либо никак.
func runMigrations(ctx context.Context, db *pgxpool.Pool) error {
	conn, err := db.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID); err != nil {
		return fmt.Errorf("lock: %w", err)
	}
	// defer выполняются в обратном порядке: сначала снимется блокировка, потом соединение вернется в пул
	defer conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockID)

	if _, err := conn.Exec(ctx,
		`CREATE TABLE IF NOT EXISTS schema_migrations (
			name       text PRIMARY KEY,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	// какие миграции уже применены
	applied := map[string]bool{}
	rows, err := conn.Query(ctx, `SELECT name FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("read schema_migrations: %w", err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		applied[name] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	// список файлов по порядку имен (001_, 002_, ...)
	entries, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	// База создана вручную до появления этого механизма: отмечаем готовое как примененное.
	if len(applied) == 0 {
		for _, name := range names {
			table, ok := baseline[name]
			if !ok {
				continue
			}
			var exists bool
			if err := conn.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, table).Scan(&exists); err != nil {
				return fmt.Errorf("check %s: %w", table, err)
			}
			if !exists {
				continue
			}
			if _, err := conn.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, name); err != nil {
				return fmt.Errorf("baseline %s: %w", name, err)
			}
			applied[name] = true
			log.Printf("migration already in place: %s", name)
		}
	}

	for _, name := range names {
		if applied[name] {
			continue
		}
		body, err := migrationFiles.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}

		tx, err := conn.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("apply %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, name); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("record %s: %w", name, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit %s: %w", name, err)
		}
		log.Printf("migration applied: %s", name)
	}
	return nil
}

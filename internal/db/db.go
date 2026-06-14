package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("创建数据库目录失败: %w", err)
		}
	}

	dsn := path + "?_journal_mode=WAL&_foreign_keys=on"
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	database.SetMaxOpenConns(1)

	if err := database.Ping(); err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	if err := migrate(database); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return database, nil
}

func migrate(db *sql.DB) error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			slug TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			sort_order INTEGER NOT NULL DEFAULT 0,
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at TEXT DEFAULT (datetime('now')),
			updated_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS tools (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			slug TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			description TEXT NOT NULL,
			icon TEXT NOT NULL,
			category_slug TEXT NOT NULL REFERENCES categories(slug),
			sort_order INTEGER NOT NULL DEFAULT 0,
			enabled INTEGER NOT NULL DEFAULT 1,
			needs_unlock INTEGER NOT NULL DEFAULT 0,
			processor TEXT NOT NULL DEFAULT 'frontend',
			created_at TEXT DEFAULT (datetime('now')),
			updated_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS site_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY,
			email TEXT NOT NULL,
			name TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'user',
			is_unlocked INTEGER NOT NULL DEFAULT 0,
			unlock_expires_at TEXT,
			avatar_url TEXT,
			last_login_at TEXT,
			created_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS unlock_codes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL UNIQUE,
			used INTEGER NOT NULL DEFAULT 0,
			used_by INTEGER REFERENCES users(id),
			created_at TEXT DEFAULT (datetime('now')),
			used_at TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS usage_stats (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tool_slug TEXT NOT NULL,
			user_id INTEGER,
			ip_hash TEXT,
			status TEXT NOT NULL DEFAULT 'success',
			duration_ms INTEGER,
			created_at TEXT DEFAULT (datetime('now'))
		)`,
	}

	for _, stmt := range tables {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("执行迁移失败: %w\nSQL: %s", err, stmt)
		}
	}

	// 索引
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_tools_slug ON tools(slug)`,
		`CREATE INDEX IF NOT EXISTS idx_tools_category ON tools(category_slug)`,
		`CREATE INDEX IF NOT EXISTS idx_categories_slug ON categories(slug)`,
		`CREATE INDEX IF NOT EXISTS idx_usage_stats_tool ON usage_stats(tool_slug)`,
		`CREATE INDEX IF NOT EXISTS idx_usage_stats_created ON usage_stats(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_unlock_codes_code ON unlock_codes(code)`,
	}

	for _, idx := range indexes {
		if _, err := db.Exec(idx); err != nil {
			return fmt.Errorf("创建索引失败: %w", err)
		}
	}

	return nil
}

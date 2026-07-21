package model

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gorm.io/gorm"
)

func migrationFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read migrations dir: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names, nil
}

func execMigrationFiles(db *gorm.DB, names []string) error {
	dir := filepath.Join("data", "migrations")
	for _, name := range names {
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		sql := strings.TrimSpace(string(body))
		if sql == "" {
			continue
		}
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("migration %s failed: %w", name, err)
		}
	}
	return nil
}

// runPreAutoMigrateMigrations renames legacy Sage tables before GORM creates sage_* duplicates.
func runPreAutoMigrateMigrations(db *gorm.DB) error {
	if db == nil || db.Dialector.Name() != "postgres" {
		return nil
	}
	names, err := migrationFiles(filepath.Join("data", "migrations"))
	if err != nil {
		return err
	}
	var pre []string
	for _, n := range names {
		if strings.HasPrefix(n, "000_") {
			pre = append(pre, n)
		}
	}
	return execMigrationFiles(db, pre)
}

// runPostAutoMigrateMigrations applies indexes, column drops, and archive tables after schema sync.
func runPostAutoMigrateMigrations(db *gorm.DB) error {
	if db == nil || db.Dialector.Name() != "postgres" {
		return nil
	}
	names, err := migrationFiles(filepath.Join("data", "migrations"))
	if err != nil {
		return err
	}
	var post []string
	for _, n := range names {
		if !strings.HasPrefix(n, "000_") {
			post = append(post, n)
		}
	}
	return execMigrationFiles(db, post)
}

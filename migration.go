package goauth // depends on you go mod init and it must be in root with static folder

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/pressly/goose/v3"
)

//go:embed migration/schema/*.sql
var migrationFiles embed.FS

func RunMigrations(ctx context.Context, db *sql.DB) error {
	goose.SetBaseFS(migrationFiles)

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}

	if err := goose.UpContext(ctx, db, "migration/schema"); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}

func SeedInitialAdmin(ctx context.Context, db *sql.DB) error {
	passwordHash := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD_HASH"))
	if passwordHash == "" {
		slog.Warn("ADMIN_PASSWORD_HASH not set; skipping initial owner seed")
		return nil
	}

	if !isBcryptHash(passwordHash) {
		return errors.New("ADMIN_PASSWORD_HASH must be a valid bcrypt hash")
	}

	username := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	email := strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))

	const query = `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ($1, $2, $3, 'admin')
		ON CONFLICT (email) DO NOTHING
	`

	if _, err := db.ExecContext(ctx, query, username, email, passwordHash); err != nil {
		return fmt.Errorf("insert initial owner: %w", err)
	}

	return nil
}

func isBcryptHash(hash string) bool {
	return strings.HasPrefix(hash, "$2a$") ||
		strings.HasPrefix(hash, "$2b$") ||
		strings.HasPrefix(hash, "$2y$")
}

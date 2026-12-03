package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// waitForMigration blocks until the last schema migration is visible, so cancelling the
// context cannot race the migration on slow disks.
func waitForMigration(t *testing.T, dbFile string) {
	t.Helper()
	assert.Eventually(t, func() bool {
		if _, err := os.Stat(dbFile); err != nil {
			return false
		}
		db, err := sql.Open("sqlite", dbFile)
		if err != nil {
			return false
		}
		defer func() { _ = db.Close() }()
		_, err = db.Exec("SELECT country FROM toggles LIMIT 0")
		return err == nil
	}, 10*time.Second, 20*time.Millisecond, "migration did not complete")
}

func TestRun(t *testing.T) {
	t.Run("returns error on invalid port", func(t *testing.T) {
		t.Setenv("DB_PATH", ":memory:")
		t.Setenv("BACKEND_PORT", "-1")

		ctx := context.Background()
		err := run(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to start server")
	})

	t.Run("shuts down cleanly on context cancellation", func(t *testing.T) {
		t.Setenv("DB_PATH", ":memory:")
		t.Setenv("BACKEND_PORT", "0")

		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			time.Sleep(200 * time.Millisecond)
			cancel()
		}()

		err := run(ctx)
		assert.NoError(t, err)
	})

	t.Run("creates nested db directory and runs with retention limit enabled", func(t *testing.T) {
		tmpDir := t.TempDir()
		dbFile := filepath.Join(tmpDir, "nested", "sub", "test.db")
		t.Setenv("DB_PATH", dbFile)
		t.Setenv("BACKEND_PORT", "0")
		t.Setenv("RETENTION_LIMIT", "500")

		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			waitForMigration(t, dbFile)
			cancel()
		}()

		err := run(ctx)
		assert.NoError(t, err)
		assert.FileExists(t, dbFile)
	})

	t.Run("returns error when config loading fails", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("IP_SALT", "")

		ctx := context.Background()
		err := run(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to load config")
	})

	t.Run("returns error when database directory creation fails", func(t *testing.T) {
		tmpDir := t.TempDir()
		filePath := filepath.Join(tmpDir, "regular_file")
		require.NoError(t, os.WriteFile(filePath, []byte("data"), 0o600))

		t.Setenv("DB_PATH", filepath.Join(filePath, "invalid", "test.db"))
		t.Setenv("BACKEND_PORT", "0")

		ctx := context.Background()
		err := run(ctx)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to create database directory")
	})
}

func TestRunRoot(t *testing.T) {
	t.Run("returns error when run fails", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("IP_SALT", "")

		err := runRoot()
		assert.Error(t, err)
	})
}

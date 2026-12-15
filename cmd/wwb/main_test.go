package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// freePort picks a port the OS considers free, so the test knows where to poll the server it starts.
// shortcut: the port is released before run binds it, so another process could grab it in between; pass a listener into run if that ever flakes.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = l.Close() }()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

// waitForServer blocks until run is serving requests, which means every migration has finished,
// without opening the database file concurrently with the app.
func waitForServer(t *testing.T, port string) {
	t.Helper()
	assert.Eventually(t, func() bool {
		res, err := http.Get("http://127.0.0.1:" + port + "/api/v1/state")
		if err != nil {
			return false
		}
		_ = res.Body.Close()
		return res.StatusCode == http.StatusOK
	}, 10*time.Second, 20*time.Millisecond, "server did not start")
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
		port := freePort(t)
		t.Setenv("DB_PATH", dbFile)
		t.Setenv("BACKEND_PORT", port)
		t.Setenv("RETENTION_LIMIT", "500")

		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			waitForServer(t, port)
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

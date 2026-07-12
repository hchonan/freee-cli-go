package main

import (
	"os"
	"testing"
)

func withTempConfig(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("FREEE_CLIENT_ID", "")
	t.Setenv("FREEE_CLIENT_SECRET", "")
	t.Setenv("FREEE_CALLBACK_PORT", "")
	cachedConfig = nil

	t.Cleanup(func() {
		cachedConfig = nil
	})

	return dir
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	previous, hadPrevious := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if hadPrevious {
			_ = os.Setenv(key, previous)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}

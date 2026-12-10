package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := `
# comment
BESZEL_TEST_A=hello
BESZEL_TEST_B="quoted value"
export BESZEL_TEST_C='single'
BESZEL_TEST_EXISTING=from-file
`
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("BESZEL_TEST_EXISTING", "from-env")
	_ = os.Unsetenv("BESZEL_TEST_A")
	_ = os.Unsetenv("BESZEL_TEST_B")
	_ = os.Unsetenv("BESZEL_TEST_C")
	t.Cleanup(func() {
		_ = os.Unsetenv("BESZEL_TEST_A")
		_ = os.Unsetenv("BESZEL_TEST_B")
		_ = os.Unsetenv("BESZEL_TEST_C")
	})

	if err := loadDotEnv(envPath); err != nil {
		t.Fatalf("loadDotEnv failed: %v", err)
	}
	if got := os.Getenv("BESZEL_TEST_A"); got != "hello" {
		t.Fatalf("expected hello, got %q", got)
	}
	if got := os.Getenv("BESZEL_TEST_B"); got != "quoted value" {
		t.Fatalf("expected quoted value, got %q", got)
	}
	if got := os.Getenv("BESZEL_TEST_C"); got != "single" {
		t.Fatalf("expected single, got %q", got)
	}
	if got := os.Getenv("BESZEL_TEST_EXISTING"); got != "from-env" {
		t.Fatalf("expected existing env to win, got %q", got)
	}

	// Missing file should be ignored without error.
	if err := loadDotEnv(filepath.Join(dir, "missing.env")); err != nil {
		t.Fatalf("expected nil for missing file, got %v", err)
	}
}

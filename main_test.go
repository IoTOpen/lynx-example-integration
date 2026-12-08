package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnconfiguredStart(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "integration")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %s: %v", out, err)
	}
	cmd := exec.Command(binary)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "lynx-integration.example.yml") {
		t.Fatalf("expected setup instructions, got %q (%v)", out, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "lynx-integration.yml")); !os.IsNotExist(err) {
		t.Fatal("startup must not create configuration files")
	}
}

package anatomy

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCILabelUsesTheRepositoryWorkflow(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".github", "workflows"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".github", "workflows", "ci.yaml"), []byte("name: CI\n"), 0644); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	run("git", "init")
	run("git", "remote", "add", "origin", "https://github.com/lpsm-dev/devkit.git")

	got := CILabel(root)
	want := "[![CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml/badge.svg)](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)"
	if got != want {
		t.Errorf("CILabel() = %q, want %q", got, want)
	}
}

func TestCILabelPrefersTaskCheckOverRelease(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".github", "workflows")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"_release.yaml", "_task-check.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("name: workflow\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	run("git", "init")
	run("git", "remote", "add", "origin", "https://github.com/lpsm-dev/homebrew-tools.git")

	got := CILabel(root)
	want := "[![CI](https://github.com/lpsm-dev/homebrew-tools/actions/workflows/_task-check.yaml/badge.svg)](https://github.com/lpsm-dev/homebrew-tools/actions/workflows/_task-check.yaml)"
	if got != want {
		t.Errorf("CILabel() = %q, want %q", got, want)
	}
}

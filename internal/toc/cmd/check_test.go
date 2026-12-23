package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckCommandAcceptsFormattedREADME(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")
	content := `# DevKit

DevKit combines tools.

[CI](https://github.com/lpsm-dev/devkit/actions/workflows/ci.yaml)

## 1. Install and use

Run the script.
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	resetRootCmd()
	readmePath = ""
	RootCmd.SetArgs([]string{"analyze", "--file", path})
	if err := RootCmd.Execute(); err != nil {
		t.Fatalf("analyze failed: %v", err)
	}

	resetRootCmd()
	checkPath = ""
	RootCmd.SetArgs([]string{"check", "--file", path})
	if err := RootCmd.Execute(); err != nil {
		t.Fatalf("check failed after analyze: %v", err)
	}
}

func TestAnalyzeIgnoresHeadingInsideFence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")
	content := "Intro\n\n```\n# not a title\n```\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	resetRootCmd()
	readmePath = ""
	RootCmd.SetArgs([]string{"analyze", "--file", path})
	if err := RootCmd.Execute(); err != nil {
		t.Fatalf("analyze failed: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "<!-- START_TABLE_OF_CONTENTS -->") {
		t.Errorf("analyze treated a fenced heading as a title:\n%s", got)
	}
}

func TestCheckCommandRejectsREADMEMissingCILabels(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")
	content := `<!-- BEGIN_DOCS -->
<a name="readme-top"></a>

# DevKit

DevKit combines tools.

<!-- START_TABLE_OF_CONTENTS -->

[1. Install and use](#1-install-and-use)<br>

<!-- END_TABLE_OF_CONTENTS -->

## 1. Install and use

Run the script.

<p align="right">(<a href="#readme-top">back to top</a>)</p>

<!-- END_DOCS -->
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	resetRootCmd()
	checkPath = ""
	RootCmd.SetArgs([]string{"check", "--file", path})
	if err := RootCmd.Execute(); err == nil {
		t.Fatal("check should reject a README without CI labels")
	}
}

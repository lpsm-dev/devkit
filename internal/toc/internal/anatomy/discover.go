package anatomy

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var githubRemotePattern = regexp.MustCompile(`github\.com[:/](?P<owner>[^/]+)/(?P<repo>[^/.]+)`)

// CILabel returns a CI badge for the repository that owns repoRoot.
// It prefers ci.yaml, then _ci.yaml, then _task-check.yaml. Release workflows are ignored.
func CILabel(repoRoot string) string {
	owner, repo, ok := githubRepo(repoRoot)
	if !ok {
		return ""
	}
	workflow := preferredWorkflow(filepath.Join(repoRoot, ".github", "workflows"))
	if workflow == "" {
		return ""
	}
	url := "https://github.com/" + owner + "/" + repo + "/actions/workflows/" + workflow
	return "[![CI](" + url + "/badge.svg)](" + url + ")"
}

func githubRepo(repoRoot string) (string, string, bool) {
	cmd := exec.Command("git", "-C", repoRoot, "remote", "get-url", "origin")
	out, err := cmd.Output()
	if err != nil {
		return "", "", false
	}
	match := githubRemotePattern.FindStringSubmatch(strings.TrimSpace(string(out)))
	if match == nil {
		return "", "", false
	}
	return match[1], match[2], true
}

func preferredWorkflow(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	for _, want := range []string{
		"ci.yaml", "ci.yml", "_ci.yaml", "_ci.yml",
		"_task-check.yaml", "_task-check.yml",
		"checks.yml", "checks.yaml",
		"ci-quality.yaml", "ci-build.yaml",
	} {
		for _, name := range names {
			if name == want {
				return name
			}
		}
	}
	return ""
}

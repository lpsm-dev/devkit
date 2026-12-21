package gitlab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func execute(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(context.Background())
	return output.String(), err
}

func assertOutput(t *testing.T, out string, err error, want string) {
	t.Helper()
	if err != nil || out != want {
		t.Fatalf("output: %q %v, want %q", out, err, want)
	}
}

func TestGroupTreeAndDryRunAcrossPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/api/v4/groups/acme%2Ftools/projects" ||
			r.URL.Query().Get("include_subgroups") != "true" || r.URL.Query().Get("with_shared") != "true" || r.Header.Get("PRIVATE-TOKEN") != "fixture" {
			t.Error("wrong projects request")
			http.Error(w, "wrong request", 400)
			return
		}
		switch r.URL.Query().Get("page") {
		case "1":
			w.Header().Set("X-Next-Page", "2")
			fmt.Fprint(w, `[{"path_with_namespace":"acme/tools/app"}]`)
		case "2":
			fmt.Fprint(w, `[{"path_with_namespace":"acme/tools/sub/lib"}]`)
		default:
			t.Error("unexpected pagination")
		}
	}))
	defer srv.Close()
	dir := t.TempDir()
	args := []string{"-u", srv.URL, "-t", "fixture", "-n", "acme/tools", "-p", dir}
	out, err := execute(t, CloneCommand("gitlabrc"), append(args, "--tree")...)
	assertOutput(t, out, err, "acme \n  tools \n    app \n    sub \n      lib \n")
	out, err = execute(t, CloneCommand("clone"), append(args, "--dry-run")...)
	assertOutput(t, out, err, "acme/tools/app\nacme/tools/sub/lib\n")
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatal("preview created files")
	}
}

func TestCloneAndFetch(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "origin.git")
	for _, args := range [][]string{{"init", "--bare", repo}, {"--git-dir", repo, "update-server-info"}} {
		if data, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("fixture git: %v %s", err, data)
		}
	}
	const origin = "http://fixture.invalid/"
	files := http.FileServer(http.Dir(base))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v4/groups/acme/projects" {
			fmt.Fprintf(w, `[{"path_with_namespace":"acme/tools/repo","http_url_to_repo":%q}]`, origin+"origin.git")
			return
		}
		if r.Header.Get("PRIVATE-TOKEN") != "" {
			t.Error("API token reached Git transport")
		}
		files.ServeHTTP(w, r)
	}))
	defer srv.Close()
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url."+srv.URL+"/.insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", origin)
	dir := t.TempDir()
	args := []string{"-u", srv.URL, "-t", "fixture", "-n", "acme", "-p", dir, "--disable-root"}
	for range 2 {
		if _, err := execute(t, CloneCommand("clone"), args...); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "tools", "repo", ".git")); err != nil {
		t.Fatal(err)
	}
}

func TestLegacyClonePrefersMainOverServerDefault(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "origin")
	for _, args := range [][]string{
		{"init", "-b", "develop", repo},
		{"-C", repo, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "--allow-empty", "-m", "fixture"},
		{"-C", repo, "branch", "main"},
		{"-C", repo, "branch", "master"},
		{"-C", repo, "update-server-info"},
	} {
		if data, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("fixture git: %v %s", err, data)
		}
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Join(repo, ".git"))))
	defer srv.Close()
	for _, check := range []struct {
		legacy bool
		want   string
	}{{true, "main"}, {false, "develop"}} {
		path := filepath.Join(t.TempDir(), "checkout")
		if err := syncProject(context.Background(), path, srv.URL, check.legacy); err != nil {
			t.Fatal(err)
		}
		out, err := git(context.Background(), "-C", path, "branch", "--show-current")
		if err != nil || strings.TrimSpace(out) != check.want {
			t.Fatalf("legacy=%v checked out %q, want %q (%v)", check.legacy, out, check.want, err)
		}
	}
}

func TestTotalsAndConflictingFlags(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("per_page") != "1" {
			t.Error("expected one result")
		}
		if r.URL.Path != "/api/v4/users" {
			w.Header().Set("X-Total", "18")
		}
		fmt.Fprint(w, "[]")
	}))
	defer srv.Close()
	args := []string{"-u", srv.URL, "-t", "fixture", "--instance-totals"}
	out, err := execute(t, CloneCommand("gitlabrc"), args...)
	if err != nil || out != "projects: 18\ngroups: 18\nusers: unavailable\n" {
		t.Fatalf("totals: %q %v", out, err)
	}
	if _, err := execute(t, CloneCommand("gitlabrc"), append(args, "--dry-run")...); !IsUsage(err) {
		t.Fatalf("expected usage error, got %v", err)
	}
}

func TestLintLegacyValuesAndNewExitStatus(t *testing.T) {
	fixture := "job:\n  script: echo hello\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.EscapedPath() != "/api/v4/projects/team%2Fapp/ci/lint" ||
			r.Header.Get("PRIVATE-TOKEN") != "fixture" {
			t.Error("wrong lint request")
		}
		var payload map[string]any
		if json.NewDecoder(r.Body).Decode(&payload) != nil || payload["content"] != fixture {
			t.Error("expected unmodified CI YAML")
		}
		fmt.Fprint(w, `{"valid":false,"errors":["invalid fixture"]}`)
	}))
	defer srv.Close()
	dir := t.TempDir()
	writeLintFixture(t, dir, fixture, srv.URL)
	out, err := execute(t, LintCommand("lint", true), "-d", dir, "--no-color", "--values", "values.yml")
	if err != nil || !strings.Contains(out, "* Status: invalid") {
		t.Fatalf("legacy lint: %q %v", out, err)
	}
	out, err = execute(t, LintCommand("lint", false), "-d", dir, "-e", srv.URL, "--project", "team/app", "-t", "fixture")
	if err != ExitStatus(1) || !strings.Contains(out, "invalid fixture") {
		t.Fatalf("lint: %q %v", out, err)
	}
}

func writeLintFixture(t *testing.T, dir, fixture, endpoint string) {
	t.Helper()
	for name, data := range map[string]string{
		".gitlab-ci.yml": fixture,
		"values.yml":     "gitlab:\n  token: fixture\n  file: .gitlab-ci.yml\n  timeout: 5\n  endpoint: " + endpoint + "/api/v4/projects/team%2Fapp/ci/lint\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestImplicitLintConfigCannotSendEnvironmentTokenToAnotherHost(t *testing.T) {
	t.Setenv("GITLAB_TOKEN", "fixture")
	for _, name := range []string{"GITLAB_URL", "GITLAB_ENDPOINT", "VALUES"} {
		t.Setenv(name, "")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("implicit configuration selected a token destination")
	}))
	defer srv.Close()
	dir := t.TempDir()
	writeLintFixture(t, dir, "job: {}\n", srv.URL)
	if _, err := execute(t, LintCommand("lint", true), "-d", dir); !IsUsage(err) {
		t.Fatalf("expected endpoint selection error, got %v", err)
	}
}

func TestImplicitCISymlinkCannotReadOutsideProject(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("lint sent a file outside the project")
	}))
	defer srv.Close()
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "unintended.yml")
	if err := os.WriteFile(outside, []byte("private fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, ".gitlab-ci.yml")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"VALUES", "GITLAB_CI_FILE", "GITLAB_TOKEN"} {
		t.Setenv(name, "")
	}
	_, err := execute(t, LintCommand("lint", false), "-d", dir, "-e", srv.URL, "--project", "fixture")
	if err == nil {
		t.Fatal("expected an error for a symlink outside the project")
	}
}

func TestRedirectDoesNotForwardToken(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("authenticated request followed redirect")
	}))
	defer target.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	a, err := newAPI(srv.URL, "fixture", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.request(context.Background(), "POST", a.base, []byte("{}")); err != httpStatus(307) {
		t.Fatalf("unexpected redirect result: %v", err)
	}
}

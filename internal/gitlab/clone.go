package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type cloneOptions struct {
	endpoint, token, namespace, path, method, level string
	noRoot, dryRun, tree, signal, version, totals   bool
	legacy                                          bool
}

func CloneCommand(name string) *cobra.Command {
	o := &cloneOptions{legacy: name == "gitlabrc"}
	c := &cobra.Command{Use: name, Short: "Clone or inspect a GitLab group", SilenceErrors: true, SilenceUsage: true,
		Args: noArgs, RunE: func(c *cobra.Command, _ []string) error { return o.run(c) }}
	c.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	f := c.Flags()
	f.StringVarP(&o.endpoint, "url", "u", "", "GitLab base URL (GITLAB_URL)")
	f.StringVarP(&o.token, "token", "t", "", "GitLab API token (GITLAB_TOKEN)")
	f.StringVarP(&o.namespace, "namespace", "n", "", "Group namespace or ID")
	f.StringVarP(&o.path, "path", "p", "", "Existing destination directory")
	f.StringVarP(&o.method, "method", "m", "", "http or ssh (GITLAB_CLONE_METHOD)")
	f.StringVar(&o.level, "log-level", "WARNING", "DEBUG, INFO, WARNING, ERROR or CRITICAL")
	f.BoolVar(&o.noRoot, "disable-root", false, "Omit the root namespace directory")
	f.BoolVar(&o.dryRun, "dry-run", false, "List projects without changing local files")
	f.BoolVar(&o.tree, "tree", false, "Print the namespace tree")
	f.BoolVar(&o.signal, "signal", false, "Exit successfully on interrupt (legacy)")
	f.BoolVar(&o.version, "version", false, "Show compatibility version")
	f.BoolVar(&o.totals, "instance-totals", false, "Show visible projects, groups and users")
	return c
}

func noArgs(_ *cobra.Command, args []string) error {
	if len(args) != 0 {
		return badUsage("unexpected positional arguments")
	}
	return nil
}

func pick(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (o *cloneOptions) run(c *cobra.Command) error {
	if c.Name() == "gitlabrc" && c.Flags().NFlag() == 0 {
		return c.Help()
	}
	if o.totals && o.hasCloneOptions(c) {
		return badUsage("--instance-totals cannot be combined with group or clone options")
	}
	if o.version {
		fmt.Fprintln(c.OutOrStdout(), "Version: 1.0.0")
		if c.Name() == "gitlabrc" {
			return ExitStatus(1)
		}
		return nil
	}
	method, err := o.validate()
	if err != nil {
		return err
	}
	ctx, stop := o.commandContext(c.Context())
	defer stop()
	err = o.work(ctx, c.OutOrStdout(), c.ErrOrStderr(), method)
	if ctx.Err() != nil && o.signal {
		fmt.Fprintln(c.OutOrStdout(), "You pressed Ctrl+C!")
		return nil
	}
	return err
}

func (o *cloneOptions) commandContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if o.signal {
		return signal.NotifyContext(ctx, os.Interrupt)
	}
	return context.WithCancel(ctx)
}

func (o *cloneOptions) validate() (string, error) {
	if !strings.Contains("|DEBUG|INFO|WARNING|ERROR|CRITICAL|", "|"+o.level+"|") || strings.Contains(o.level, "|") {
		return "", badUsage("invalid log level")
	}
	method := strings.ToLower(pick(o.method, os.Getenv("GITLAB_CLONE_METHOD"), "http"))
	if !o.totals && method != "http" && method != "ssh" {
		return "", badUsage("clone method must be http or ssh")
	}
	return method, nil
}

func (o *cloneOptions) hasCloneOptions(c *cobra.Command) bool {
	for _, name := range []string{"namespace", "path", "method", "tree", "dry-run", "disable-root", "version", "signal"} {
		if c.Flags().Changed(name) {
			return true
		}
	}
	return false
}

func (o *cloneOptions) work(ctx context.Context, out, stderr io.Writer, method string) error {
	endpoint := pick(o.endpoint, os.Getenv("GITLAB_URL"))
	token := pick(o.token, os.Getenv("GITLAB_TOKEN"))
	if endpoint == "" || token == "" {
		return badUsage("set GITLAB_URL and GITLAB_TOKEN or supply --url and --token")
	}
	a, err := newAPI(strings.TrimRight(endpoint, "/")+"/api/v4", token, 15*time.Second)
	if err != nil {
		return err
	}
	if o.totals {
		return a.totals(ctx, out, stderr)
	}
	if o.namespace == "" {
		return errors.New("we need a namespace")
	}
	dir, err := existingDirectory(pick(o.path, "."))
	if err != nil {
		return err
	}
	projects, err := a.projects(ctx, o.namespace)
	if err != nil {
		return err
	}
	return o.reportProjects(ctx, out, stderr, projects, dir, method)
}

func (o *cloneOptions) reportProjects(ctx context.Context, out, stderr io.Writer, projects []project, dir, method string) error {
	switch {
	case o.tree:
		printTree(out, projects)
	case o.dryRun:
		for _, project := range projects {
			fmt.Fprintln(out, project.Path)
		}
	default:
		return o.syncProjects(ctx, stderr, projects, dir, method)
	}
	return nil
}

func existingDirectory(path string) (string, error) {
	dir, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", errors.New("destination path does not exist")
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return "", errors.New("destination path must be an existing directory")
	}
	return dir, nil
}

func (a api) totals(ctx context.Context, out, stderr io.Writer) error {
	failed := false
	for _, resource := range []string{"projects", "groups", "users"} {
		_, headers, err := a.request(ctx, http.MethodGet, a.base+"/"+resource+"?per_page=1", nil)
		if err == httpStatus(401) {
			return errors.New("GitLab authentication failed")
		}
		total := headers.Get("X-Total")
		n, parseErr := strconv.ParseUint(total, 10, 64)
		if err != nil || (total != "" && parseErr != nil) {
			fmt.Fprintf(stderr, "Could not read %s total\n", resource)
			failed = true
		}
		if err != nil || parseErr != nil {
			fmt.Fprintf(out, "%s: unavailable\n", resource)
		} else {
			fmt.Fprintf(out, "%s: %d\n", resource, n)
		}
	}
	if failed {
		return ExitStatus(1)
	}
	return nil
}

type project struct {
	Path  string `json:"path_with_namespace"`
	HTTP  string `json:"http_url_to_repo"`
	SSH   string `json:"ssh_url_to_repo"`
	Empty bool   `json:"empty_repo"`
}

func (a api) projects(ctx context.Context, group string) ([]project, error) {
	endpoint := a.base + "/groups/" + url.PathEscape(group) + "/projects"
	var projects []project
	for page := 1; page <= 10000; page++ {
		query := fmt.Sprintf("?include_subgroups=true&with_shared=true&per_page=100&page=%d", page)
		data, headers, err := a.request(ctx, http.MethodGet, endpoint+query, nil)
		if err != nil {
			return nil, err
		}
		var batch []project
		if err := json.Unmarshal(data, &batch); err != nil || batch == nil {
			return nil, errors.New("invalid GitLab projects response")
		}
		projects = append(projects, batch...)
		if headers.Get("X-Next-Page") == "" && len(batch) < 100 {
			return projects, nil
		}
		if next := headers.Get("X-Next-Page"); next != "" && next != strconv.Itoa(page+1) {
			return nil, errors.New("invalid GitLab pagination")
		}
	}
	return nil, errors.New("GitLab pagination limit exceeded")
}

func printTree(out io.Writer, projects []project) {
	type node struct {
		name     string
		children []*node
	}
	root := &node{}
	for _, project := range projects {
		parent := root
		for _, part := range strings.Split(project.Path, "/") {
			var child *node
			for _, candidate := range parent.children {
				if candidate.name == part {
					child = candidate
					break
				}
			}
			if child == nil {
				child = &node{name: part}
				parent.children = append(parent.children, child)
			}
			parent = child
		}
	}
	var emit func(*node, string)
	emit = func(parent *node, indent string) {
		for _, child := range parent.children {
			fmt.Fprintln(out, indent+child.name+" ")
			emit(child, indent+"  ")
		}
	}
	emit(root, "")
}

func (o *cloneOptions) syncProjects(ctx context.Context, stderr io.Writer, projects []project, dir, method string) error {
	for _, project := range projects {
		remote := project.HTTP
		if method == "ssh" {
			remote = project.SSH
		}
		target, err := destination(dir, project.Path, o.noRoot)
		if err != nil {
			return err
		}
		if o.level == "INFO" || o.level == "DEBUG" {
			fmt.Fprintln(stderr, "Clone/fetch", target)
		}
		if err := syncProject(ctx, target, remote, o.legacy && !project.Empty); err != nil {
			return err
		}
	}
	return nil
}

func destination(dir, path string, noRoot bool) (string, error) {
	parts := strings.Split(strings.ToLower(path), "/")
	if len(parts) < 2 {
		return "", errors.New("invalid GitLab project namespace")
	}
	for _, part := range parts {
		if !validPathComponent(part) {
			return "", errors.New("invalid GitLab project path")
		}
	}
	if noRoot {
		parts = parts[1:]
	}
	for _, part := range parts {
		dir = filepath.Join(dir, part)
		if info, err := os.Lstat(dir); err == nil && !info.IsDir() {
			return "", errors.New("project destination contains a file or symlink")
		} else if err != nil && !os.IsNotExist(err) {
			return "", errors.New("could not inspect project destination")
		}
	}
	return dir, nil
}

func validPathComponent(part string) bool {
	return part != "" && part != "." && part != ".." && part != ".git" &&
		!strings.ContainsAny(part, "\\:\x00")
}

func syncProject(ctx context.Context, path, remote string, legacyBranch bool) error {
	if remote == "" || strings.HasPrefix(remote, "-") {
		return errors.New("GitLab returned an invalid clone URL")
	}
	if _, err := os.Stat(path); err == nil {
		return fetchProject(ctx, path, remote)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return errors.New("could not create clone destination")
	}
	args := []string{"clone"}
	if legacyBranch {
		branch, err := preferredBranch(ctx, remote)
		if err != nil {
			return err
		}
		if branch != "" {
			args = append(args, "--branch", branch)
		}
	}
	_, err := git(ctx, append(args, "--", remote, path)...)
	return err
}

func fetchProject(ctx context.Context, path, remote string) error {
	actual, err := git(ctx, "-C", path, "config", "--get", "remote.origin.url")
	top, topErr := git(ctx, "-C", path, "rev-parse", "--show-toplevel")
	abs, absErr := filepath.Abs(path)
	if err != nil || topErr != nil || absErr != nil ||
		strings.TrimSpace(actual) != remote || strings.TrimSpace(top) != abs {
		return errors.New("existing destination is not the expected Git repository")
	}
	_, err = git(ctx, "-C", path, "fetch", "--all")
	return err
}

func preferredBranch(ctx context.Context, remote string) (string, error) {
	heads, err := git(ctx, "ls-remote", "--heads", "--", remote)
	if err != nil {
		return "", err
	}
	var master bool
	for line := range strings.SplitSeq(strings.TrimSpace(heads), "\n") {
		_, ref, _ := strings.Cut(line, "\t")
		switch ref {
		case "refs/heads/main":
			return "main", nil
		case "refs/heads/master":
			master = true
		}
	}
	if master {
		return "master", nil
	}
	if strings.TrimSpace(heads) == "" {
		return "", nil
	}
	return "", errors.New("legacy clone expects the main or master branch")
}

func git(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "protocol.allow=never",
		"-c", "protocol.http.allow=always", "-c", "protocol.https.allow=always", "-c", "protocol.ssh.allow=always"}, args...)...)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GITLAB_TOKEN=") && !strings.HasPrefix(entry, "GIT_ALLOW_PROTOCOL=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	output, err := cmd.Output()
	if err != nil {
		return "", errors.New("Git command failed")
	}
	return string(output), nil
}

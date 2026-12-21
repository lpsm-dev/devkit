package gitlab

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

type lintOptions struct {
	endpoint, token, file, directory, timeout, values, log, project, ref string
	noColor, verbose, helper, version, dryRun                            bool
	legacy                                                               bool
}

func LintCommand(name string, legacy bool) *cobra.Command {
	o := &lintOptions{legacy: legacy}
	c := &cobra.Command{Use: name, Short: "Validate a GitLab CI YAML file with the GitLab API", SilenceErrors: true, SilenceUsage: true,
		Args: noArgs, RunE: func(c *cobra.Command, _ []string) error { return o.run(c) }}
	c.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	f := c.Flags()
	f.StringVarP(&o.endpoint, "endpoint", "e", "", "Full lint endpoint or GitLab base URL (GITLAB_ENDPOINT)")
	f.StringVarP(&o.token, "token", "t", "", "GitLab API token (GITLAB_TOKEN)")
	f.StringVarP(&o.file, "file", "f", "", "CI YAML file (GITLAB_CI_FILE)")
	f.StringVarP(&o.directory, "directory", "d", ".", "Base directory for relative configuration and CI files")
	f.StringVarP(&o.timeout, "timeout", "T", "", "Request timeout in seconds (TIMEOUT)")
	f.StringVarP(&o.values, "values", "v", "", "Legacy values YAML file (VALUES)")
	f.StringVarP(&o.log, "log", "l", "", "Append validation status to a log file (LOG_FILE)")
	f.BoolVarP(&o.noColor, "no-color", "n", false, "Disable colored status")
	f.BoolVar(&o.verbose, "verbose", false, "Show validation details")
	f.BoolVar(&o.helper, "helper", false, "Show help (legacy spelling)")
	f.BoolVarP(&o.version, "version", "V", false, "Show compatibility version")
	f.StringVar(&o.project, "project", "", "GitLab project ID or path (GITLAB_PROJECT)")
	f.StringVar(&o.ref, "ref", "", "Branch or tag used during simulation")
	f.BoolVar(&o.dryRun, "dry-run", false, "Simulate pipeline creation with the GitLab API")
	return c
}

type lintValues struct {
	GitLab struct {
		Endpoint string `yaml:"endpoint"`
		Token    string `yaml:"token"`
		File     string `yaml:"file"`
		Timeout  string `yaml:"timeout"`
	} `yaml:"gitlab"`
}

func (o *lintOptions) load() (lintValues, error) {
	var result lintValues
	name := pick(o.values, os.Getenv("VALUES"))
	optional := name == ""
	if optional {
		if o.legacy {
			if _, err := os.Lstat(fileIn(o.directory, "values.yml")); err == nil {
				return result, badUsage("select the legacy values file explicitly with --values")
			}
		}
		return result, nil
	}
	data, err := readFile(fileIn(o.directory, name))
	if err != nil || yaml.Unmarshal(data, &result) != nil {
		return result, errors.New("could not read GitLab lint values YAML")
	}
	return result, nil
}

func (o *lintOptions) run(c *cobra.Command) error {
	if o.helper {
		return c.Help()
	}
	if o.version {
		fmt.Fprintln(c.OutOrStdout(), "GitLab CI Lint Version: 0.1.6")
		return nil
	}
	v, err := o.load()
	if err != nil {
		return err
	}
	o.project = pick(o.project, os.Getenv("GITLAB_PROJECT"))
	endpoint := pick(o.endpoint, v.GitLab.Endpoint, os.Getenv("GITLAB_ENDPOINT"), os.Getenv("GITLAB_URL"), "https://gitlab.com")
	target, err := lintEndpoint(endpoint, o.project)
	if err != nil {
		return err
	}
	a, err := o.client(target, v)
	if err != nil {
		return err
	}
	content, err := o.readCI(pick(o.file, v.GitLab.File, os.Getenv("GITLAB_CI_FILE")))
	if err != nil {
		return errors.New("could not read the CI YAML file")
	}
	return o.validate(c, a, content)
}

func (o *lintOptions) client(target string, v lintValues) (api, error) {
	seconds, err := strconv.Atoi(pick(o.timeout, v.GitLab.Timeout, os.Getenv("TIMEOUT"), "10"))
	if err != nil || seconds <= 0 || seconds > 3600 {
		return api{}, badUsage("timeout must be between 1 and 3600 seconds")
	}
	return newAPI(target, pick(o.token, v.GitLab.Token, os.Getenv("GITLAB_TOKEN")), time.Duration(seconds)*time.Second)
}

// A discovered CI file belongs to the selected project. Explicit file
// options may point at external files selected by the caller.
func (o *lintOptions) readCI(path string) ([]byte, error) {
	if path != "" {
		return readFile(fileIn(o.directory, path))
	}
	root, err := os.OpenRoot(o.directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	file, err := root.Open(".gitlab-ci.yml")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return readRegular(file)
}

func lintEndpoint(base, project string) (string, error) {
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/ci/lint") {
		return base, nil
	}
	if project == "" {
		return "", badUsage("provide --project or a full /ci/lint endpoint")
	}
	if !strings.HasSuffix(base, "/api/v4") {
		base += "/api/v4"
	}
	return base + "/projects/" + url.PathEscape(project) + "/ci/lint", nil
}

func fileIn(dir, name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	return filepath.Join(dir, name)
}

func readFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readRegular(f)
}

func readRegular(f *os.File) ([]byte, error) {
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > responseLimit {
		return nil, errors.New("expected a regular file within the size limit")
	}
	data, err := io.ReadAll(io.LimitReader(f, responseLimit+1))
	if len(data) > responseLimit {
		return nil, errors.New("file exceeds the size limit")
	}
	return data, err
}

type lintResult struct {
	Valid    *bool    `json:"valid"`
	Status   string   `json:"status"`
	Errors   []string `json:"errors"`
	Warnings []string `json:"warnings"`
}

func (o *lintOptions) validate(c *cobra.Command, a api, content []byte) error {
	body, err := json.Marshal(struct {
		Content string `json:"content"`
		DryRun  bool   `json:"dry_run,omitempty"`
		Ref     string `json:"ref,omitempty"`
	}{string(content), o.dryRun, o.ref})
	if err != nil {
		return err
	}
	data, _, err := a.request(c.Context(), http.MethodPost, a.base, body)
	if err != nil {
		return err
	}
	var result lintResult
	if json.Unmarshal(data, &result) != nil ||
		(result.Valid == nil && result.Status != "valid" && result.Status != "invalid") {
		return errors.New("invalid GitLab CI Lint response")
	}
	valid := result.Status == "valid"
	if result.Valid != nil {
		valid = *result.Valid
	}
	return o.report(c.OutOrStdout(), result, valid)
}

func (o *lintOptions) report(out io.Writer, result lintResult, valid bool) error {
	status := "invalid"
	line := "Your GitLab CI File is Invalid."
	if valid {
		status = "valid"
		line = "Your GitLab CI File is Okay."
	}
	if o.legacy {
		fmt.Fprintf(out, "\nSuccessful request!\n\nResult: %s\n\nInformation:\n\n* Status: %s\n", line, status)
	} else {
		fmt.Fprintln(out, line)
	}
	for index, message := range result.Errors {
		fmt.Fprintf(out, "Error %d - %s\n", index, message)
	}
	for _, warning := range result.Warnings {
		fmt.Fprintf(out, "Warning - %s\n", warning)
	}
	if o.verbose {
		fmt.Fprintf(out, "%d errors, %d warnings\n", len(result.Errors), len(result.Warnings))
	}
	if name := pick(o.log, os.Getenv("LOG_FILE")); name != "" {
		if err := appendStatus(fileIn(o.directory, name), status); err != nil {
			return err
		}
	}
	if !valid && !o.legacy {
		return ExitStatus(1)
	}
	return nil
}

func appendStatus(path, status string) error {
	log, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil {
		return errors.New("could not open the lint log")
	}
	_, writeErr := fmt.Fprintln(log, status)
	closeErr := log.Close()
	if writeErr != nil || closeErr != nil {
		return errors.New("could not write the lint log")
	}
	return nil
}

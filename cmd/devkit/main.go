package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lpsm-dev/devkit/internal/gitlab"
	registry "github.com/lpsm-dev/devkit/internal/registry/commands"
	toc "github.com/lpsm-dev/devkit/internal/toc/cmd"
	"github.com/spf13/cobra"
)

var version = "dev"

func main() {
	os.Exit(run(context.Background(), os.Args))
}

func run(ctx context.Context, args []string) int {
	name := strings.TrimSuffix(filepath.Base(args[0]), ".exe")
	root := command(name)
	root.SetArgs(args[1:])
	if err := root.ExecuteContext(ctx); err != nil {
		var status gitlab.ExitStatus
		if errors.As(err, &status) {
			return int(status)
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		switch name {
		case "drprune":
			return 255
		case "gitlabrc", "lint", "gitlab-ci-lint":
			if gitlab.IsUsage(err) {
				return 2
			}
		}
		return 1
	}
	return 0
}

func command(name string) *cobra.Command {
	toc.Version = version
	switch name {
	case "gtoc":
		return toc.Command()
	case "drprune":
		return registry.Command()
	case "gitlabrc":
		return gitlab.CloneCommand(name)
	case "lint", "gitlab-ci-lint":
		return gitlab.LintCommand(name, true)
	}
	root := &cobra.Command{Use: "devkit", Short: "Repository maintenance tools", Version: version, SilenceErrors: true, SilenceUsage: true}
	reg := &cobra.Command{Use: "registry", Short: "Inspect and prune container image versions"}
	prune := registry.Command()
	prune.Use = "prune"
	prune.SilenceErrors = true
	prune.SilenceUsage = true
	reg.AddCommand(prune)
	docs := &cobra.Command{Use: "docs", Short: "Maintain Markdown documentation"}
	markdown := toc.Command()
	markdown.Use = "toc"
	docs.AddCommand(markdown)
	gl := &cobra.Command{Use: "gitlab", Short: "Work with GitLab projects and CI"}
	ci := &cobra.Command{Use: "ci", Short: "Validate GitLab CI files"}
	ci.AddCommand(gitlab.LintCommand("lint", false))
	gl.AddCommand(gitlab.CloneCommand("clone"), ci)
	root.AddCommand(reg, docs, gl)
	return root
}

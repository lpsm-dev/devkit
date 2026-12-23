package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lpsm-dev/devkit/internal/toc/internal/anatomy"
	"github.com/lpsm-dev/devkit/internal/toc/internal/generator"
	"github.com/lpsm-dev/devkit/internal/toc/internal/logger"
	"github.com/spf13/cobra"
)

var readmePath string

const (
	beginDocsMarker = "<!-- BEGIN_DOCS -->"
	endDocsMarker   = "<!-- END_DOCS -->"
	readmeAnchor    = "<a name=\"readme-top\"></a>"
)

// analyzeCmd formats a README into the shared root anatomy.
var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Format README.md into the shared root anatomy",
	Long: `Format README.md into the shared root anatomy:
- title, description, CI labels, summary, numbered sections
- one back-to-top link at the end`,
	Args: cobra.MaximumNArgs(1),
	RunE: runAnalyze,
}

func runAnalyze(cmd *cobra.Command, args []string) error {
	if len(args) > 0 && readmePath == "" {
		readmePath = args[0]
	}
	if readmePath == "" {
		readmePath = "README.md"
	}

	absFilePath, err := filepath.Abs(readmePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}
	if _, err := os.Stat(absFilePath); os.IsNotExist(err) {
		return fmt.Errorf("file does not exist: %s", absFilePath)
	}

	content, err := os.ReadFile(absFilePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}
	contentStr := string(content)

	if anatomy.HasTitle(contentStr) {
		return formatRootREADME(absFilePath, contentStr)
	}
	return addDocMarkers(absFilePath, contentStr)
}

func formatRootREADME(absFilePath, content string) error {
	formatted := anatomy.Format(content, anatomy.CILabel(repoRoot(absFilePath)))
	if err := os.WriteFile(absFilePath, []byte(formatted), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	gen := generator.NewGenerator(absFilePath, 0, nil)
	toc, err := gen.Generate()
	if err != nil {
		return fmt.Errorf("failed to generate table of contents: %w", err)
	}
	if err := gen.UpdateFile(toc); err != nil {
		return fmt.Errorf("failed to update file: %w", err)
	}
	fmt.Printf("Successfully formatted %s\n", readmePath)
	return nil
}

func addDocMarkers(absFilePath, content string) error {
	if !strings.Contains(content, beginDocsMarker) {
		content = beginDocsMarker + "\n" + readmeAnchor + "\n\n" + content
	}
	if !strings.Contains(content, endDocsMarker) {
		content = strings.TrimRight(content, "\n") + "\n\n" + endDocsMarker + "\n"
	}
	if err := os.WriteFile(absFilePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	logger.Info("File updated successfully", "path", readmePath)
	fmt.Printf("Successfully updated %s with best practices\n", readmePath)
	return nil
}

func repoRoot(filePath string) string {
	dir := filepath.Dir(filePath)
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return dir
	}
	return strings.TrimSpace(string(out))
}

func init() {
	analyzeCmd.Flags().StringVar(&readmePath, "file", "", "Path to the README.md file to analyze")
}

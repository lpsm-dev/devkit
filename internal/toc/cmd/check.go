package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/lpsm-dev/devkit/internal/toc/internal/anatomy"
	"github.com/spf13/cobra"
)

var checkPath string

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Check that README.md follows the shared root anatomy",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runCheck,
}

func runCheck(cmd *cobra.Command, args []string) error {
	if len(args) > 0 && checkPath == "" {
		checkPath = args[0]
	}
	if checkPath == "" {
		checkPath = "README.md"
	}
	absFilePath, err := filepath.Abs(checkPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}
	content, err := os.ReadFile(absFilePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}
	if err := anatomy.Check(string(content)); err != nil {
		return fmt.Errorf("%s: %w", checkPath, err)
	}
	fmt.Printf("%s follows the shared root anatomy\n", checkPath)
	return nil
}

func init() {
	checkCmd.Flags().StringVar(&checkPath, "file", "", "Path to the README.md file to check")
}

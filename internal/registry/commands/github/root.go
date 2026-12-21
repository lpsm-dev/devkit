package github

import (
	"os"

	"github.com/spf13/cobra"
)

var token, username, container string

func NewCmd() *cobra.Command {
	var rootCmd = &cobra.Command{
		Use:   "gh",
		Short: "Perform github operations",
		Long:  ``,
	}

	rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		if parent := rootCmd.Parent(); parent != nil && parent.PersistentPreRun != nil {
			parent.PersistentPreRun(cmd, args)
		}
		if !cmd.Flags().Changed("token") {
			token = os.Getenv("GH_TOKEN")
		}
	}
	rootCmd.PersistentFlags().StringVarP(&token, "token", "t", "", "GitHub API Token (*)")
	rootCmd.PersistentFlags().StringVarP(&username, "name", "n", os.Getenv("GH_USERNAME"), "GitHub User/Organization Name (*)")
	rootCmd.PersistentFlags().StringVarP(&container, "container", "c", os.Getenv("GH_CONTAINER"), "GitHub Container Name (*)")

	rootCmd.AddCommand(NewCmdImages())
	rootCmd.AddCommand(NewCmdInsights())
	return rootCmd
}

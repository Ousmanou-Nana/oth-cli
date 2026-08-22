package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "oth-cli",
	Short: "A cli tool for easy blueprint generation and project management",
	Long: "A cli tool for easy blueprint generation and project management",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.Flags().BoolP("help", "h", false, "Help for all oth commands")
}

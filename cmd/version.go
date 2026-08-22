package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Ousmanou-Nana/oth-cli/internal/buildinfo"
)
// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Display OTH version information.",

	Run: func(cmd *cobra.Command, args []string) {
		info := buildinfo.Get()

		fmt.Fprintln(cmd.OutOrStdout(), info.String())
	},
}

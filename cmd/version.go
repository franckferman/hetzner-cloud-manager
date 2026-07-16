package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is the build version. It defaults to "dev" and is meant to be
// overridden at build time via:
//
//	-ldflags "-X github.com/franckferman/hetzner-cloud-manager/cmd.Version=v1.2.3"
var Version = "dev"

func init() {
	rootCmd.AddCommand(versionCmd())
}

// versionCmd prints the build version.
func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		RunE: func(_ *cobra.Command, _ []string) error {
			if isJSON() {
				return printJSON(map[string]string{"version": Version})
			}
			fmt.Println(Version)
			return nil
		},
	}
}

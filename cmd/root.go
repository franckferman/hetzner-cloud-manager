// Package cmd holds the CLI (cobra) commands. It is not meant to be imported;
// the reusable API surface lives under pkg/.
package cmd

import (
	"fmt"
	"os"

	"github.com/franckferman/hetzner-cloud-manager/pkg/client"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

var (
	flagToken  string
	flagOutput string
)

var rootCmd = &cobra.Command{
	Use:   "hetzner-cloud-manager",
	Short: "Red-team-oriented CLI + Go library for the Hetzner Cloud API (VPS only)",
	Long: `hetzner-cloud-manager drives the Hetzner Cloud API directly via hcloud-go —
no subprocess, no string parsing, proper Go types throughout.

Scoped to Hetzner Cloud (cloud servers / VPS): create/list/delete/power servers,
manage SSH keys, firewalls, private networks, floating IPs, volumes and snapshots,
plus higher-level red-team abstractions (campaign, rotate-ips, rebuild, audit).

Auth: set the HCLOUD_TOKEN environment variable (or pass --token).`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagToken, "token", "", "Hetzner Cloud API token (default: $HCLOUD_TOKEN)")
	rootCmd.PersistentFlags().StringVarP(&flagOutput, "output", "o", "table", "output format: table|json")
}

// newClient builds an authenticated API client from the shared flags/env.
func newClient() (*hcloud.Client, error) {
	return client.New(flagToken)
}

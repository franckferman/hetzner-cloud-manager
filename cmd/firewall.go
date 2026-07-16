package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/franckferman/hetzner-cloud-manager/pkg/firewall"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

func init() {
	firewallCmd := &cobra.Command{
		Use:     "firewall",
		Aliases: []string{"fw"},
		Short:   "Manage cloud firewalls",
	}

	firewallCmd.AddCommand(
		firewallListCmd(),
		firewallGetCmd(),
		firewallDeleteCmd(),
		firewallCreateCmd(),
		firewallApplyCmd(),
		firewallDetachCmd(),
		firewallPresetCmd(),
	)
	rootCmd.AddCommand(firewallCmd)
}

func firewallListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List firewalls",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			fws, err := firewall.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(fws)
			}
			rows := make([][]string, 0, len(fws))
			for _, f := range fws {
				rows = append(rows, []string{
					strconv.FormatInt(f.ID, 10), f.Name,
					strconv.Itoa(len(f.Rules)), strconv.Itoa(len(f.AppliedTo)),
				})
			}
			printTable([]string{"ID", "NAME", "RULES", "APPLIED"}, rows)
			return nil
		},
	}
}

func firewallGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id|name>", Short: "Show a firewall", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			f, err := firewall.New(c).Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(f)
			}
			rows := [][]string{
				{"ID", strconv.FormatInt(f.ID, 10)}, {"Name", f.Name},
				{"Applied to", strconv.Itoa(len(f.AppliedTo))},
			}
			for i, r := range f.Rules {
				rows = append(rows, []string{fmt.Sprintf("Rule %d", i+1), ruleString(r)})
			}
			if len(f.Rules) == 0 {
				rows = append(rows, []string{"Rules", "(none: default-deny inbound)"})
			}
			printTable([]string{"FIELD", "VALUE"}, rows)
			return nil
		},
	}
}

func firewallDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id|name>", Aliases: []string{"rm"}, Short: "Delete a firewall", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := firewall.New(c).Delete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("deleted firewall %s\n", args[0])
			return nil
		},
	}
}

func firewallCreateCmd() *cobra.Command {
	var preset string
	cmd := &cobra.Command{
		Use: "create <name>", Short: "Create a firewall (optionally from a preset)", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			var rules []hcloud.FirewallRule
			if preset != "" {
				rules, err = firewall.Preset(preset)
				if err != nil {
					return err
				}
			}
			f, err := firewall.New(c).Create(context.Background(), args[0], rules, nil)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(f)
			}
			fmt.Printf("created firewall %d (%s) with %d rule(s)\n", f.ID, f.Name, len(f.Rules))
			return nil
		},
	}
	cmd.Flags().StringVar(&preset, "preset", "", "rule preset ("+strings.Join(firewall.PresetNames(), ", ")+")")
	return cmd
}

func firewallApplyCmd() *cobra.Command {
	return &cobra.Command{
		Use: "apply <fw> <server>", Short: "Apply a firewall to a server", Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := firewall.New(c).Apply(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("applied firewall %s to server %s\n", args[0], args[1])
			return nil
		},
	}
}

func firewallDetachCmd() *cobra.Command {
	return &cobra.Command{
		Use: "detach <fw> <server>", Short: "Detach a firewall from a server", Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := firewall.New(c).Detach(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("detached firewall %s from server %s\n", args[0], args[1])
			return nil
		},
	}
}

func firewallPresetCmd() *cobra.Command {
	presetCmd := &cobra.Command{
		Use:   "preset",
		Short: "Work with firewall rule presets",
	}
	presetCmd.AddCommand(&cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List available presets",
		RunE: func(_ *cobra.Command, _ []string) error {
			names := firewall.PresetNames()
			if isJSON() {
				return printJSON(names)
			}
			rows := make([][]string, 0, len(names))
			for _, n := range names {
				rules, _ := firewall.Preset(n)
				parts := make([]string, 0, len(rules))
				for _, r := range rules {
					parts = append(parts, ruleString(r))
				}
				summary := strings.Join(parts, "; ")
				if summary == "" {
					summary = "(default-deny inbound)"
				}
				rows = append(rows, []string{n, summary})
			}
			printTable([]string{"PRESET", "INBOUND"}, rows)
			return nil
		},
	})
	return presetCmd
}

// ruleString renders a firewall rule as a compact "dir proto/port from sources"
// string for table output.
func ruleString(r hcloud.FirewallRule) string {
	port := "*"
	if r.Port != nil {
		port = *r.Port
	}
	srcs := make([]string, 0, len(r.SourceIPs))
	for _, ip := range r.SourceIPs {
		srcs = append(srcs, ip.String())
	}
	src := strings.Join(srcs, ",")
	if src == "" {
		src = "any"
	}
	return fmt.Sprintf("%s %s/%s from %s", r.Direction, r.Protocol, port, src)
}

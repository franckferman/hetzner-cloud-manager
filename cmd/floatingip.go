package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/franckferman/hetzner-cloud-manager/pkg/floatingip"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

// floatingIPAddr returns a Floating IP's address, or "-" when unset.
func floatingIPAddr(f *hcloud.FloatingIP) string {
	if f.IP != nil {
		return f.IP.String()
	}
	return "-"
}

// floatingIPServer returns the assigned server ID, or "-" when unassigned.
func floatingIPServer(f *hcloud.FloatingIP) string {
	if f.Server != nil {
		return strconv.FormatInt(f.Server.ID, 10)
	}
	return "-"
}

// dash returns s, or "-" when empty.
func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func init() {
	floatingIPCmd := &cobra.Command{
		Use:     "floating-ip",
		Aliases: []string{"fip", "floatingip"},
		Short:   "Manage floating IPs (reassignable for IP rotation)",
	}

	floatingIPCmd.AddCommand(
		floatingIPListCmd(),
		floatingIPGetCmd(),
		floatingIPCreateCmd(),
		floatingIPDeleteCmd(),
		floatingIPAssignCmd(),
		floatingIPUnassignCmd(),
	)
	rootCmd.AddCommand(floatingIPCmd)
}

func floatingIPListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List floating IPs",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			fips, err := floatingip.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(fips)
			}
			rows := make([][]string, 0, len(fips))
			for _, f := range fips {
				rows = append(rows, []string{
					strconv.FormatInt(f.ID, 10), floatingIPAddr(f), string(f.Type),
					floatingIPServer(f), dash(f.Description),
				})
			}
			printTable([]string{"ID", "IP", "TYPE", "SERVER", "DESC"}, rows)
			return nil
		},
	}
}

func floatingIPGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id>", Short: "Show a floating IP", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			f, err := floatingip.New(c).Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(f)
			}
			loc := "-"
			if f.HomeLocation != nil {
				loc = f.HomeLocation.Name
			}
			printTable([]string{"FIELD", "VALUE"}, [][]string{
				{"ID", strconv.FormatInt(f.ID, 10)}, {"IP", floatingIPAddr(f)},
				{"Type", string(f.Type)}, {"Server", floatingIPServer(f)},
				{"Location", loc}, {"Description", dash(f.Description)},
			})
			return nil
		},
	}
}

func floatingIPCreateCmd() *cobra.Command {
	var typ, location, description string
	cmd := &cobra.Command{
		Use: "create", Short: "Create a floating IP",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			f, err := floatingip.New(c).Create(context.Background(), typ, location, description)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(f)
			}
			fmt.Printf("created floating IP %d (%s)\n", f.ID, floatingIPAddr(f))
			return nil
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&typ, "type", "ipv4", "floating IP type: ipv4|ipv6")
	fl.StringVar(&location, "location", "nbg1", "home location (e.g. nbg1, fsn1, hel1)")
	fl.StringVar(&description, "description", "", "description")
	return cmd
}

func floatingIPDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id>", Aliases: []string{"rm"}, Short: "Delete a floating IP", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := floatingip.New(c).Delete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("deleted floating IP %s\n", args[0])
			return nil
		},
	}
}

func floatingIPAssignCmd() *cobra.Command {
	return &cobra.Command{
		Use: "assign <fip-id> <server>", Short: "Assign a floating IP to a server", Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := floatingip.New(c).Assign(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("assigned floating IP %s to %s\n", args[0], args[1])
			return nil
		},
	}
}

func floatingIPUnassignCmd() *cobra.Command {
	return &cobra.Command{
		Use: "unassign <fip-id>", Short: "Unassign a floating IP from its server", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := floatingip.New(c).Unassign(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("unassigned floating IP %s\n", args[0])
			return nil
		},
	}
}

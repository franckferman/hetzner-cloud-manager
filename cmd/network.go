package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/franckferman/hetzner-cloud-manager/pkg/network"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

// ipRange returns a network's IP range as a string, or "-" when unset.
func ipRange(n *hcloud.Network) string {
	if n.IPRange != nil {
		return n.IPRange.String()
	}
	return "-"
}

func init() {
	networkCmd := &cobra.Command{
		Use:     "network",
		Aliases: []string{"net"},
		Short:   "Manage private networks",
	}

	networkCmd.AddCommand(
		networkListCmd(),
		networkGetCmd(),
		networkCreateCmd(),
		networkDeleteCmd(),
		networkAddSubnetCmd(),
	)
	rootCmd.AddCommand(networkCmd)
}

func networkListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List private networks",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			nets, err := network.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(nets)
			}
			rows := make([][]string, 0, len(nets))
			for _, n := range nets {
				rows = append(rows, []string{
					strconv.FormatInt(n.ID, 10), n.Name, ipRange(n),
					strconv.Itoa(len(n.Servers)),
				})
			}
			printTable([]string{"ID", "NAME", "IP-RANGE", "SERVERS"}, rows)
			return nil
		},
	}
}

func networkGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id|name>", Short: "Show a private network", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			n, err := network.New(c).Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(n)
			}
			printTable([]string{"FIELD", "VALUE"}, [][]string{
				{"ID", strconv.FormatInt(n.ID, 10)}, {"Name", n.Name},
				{"IP-Range", ipRange(n)}, {"Servers", strconv.Itoa(len(n.Servers))},
				{"Subnets", strconv.Itoa(len(n.Subnets))},
			})
			return nil
		},
	}
}

func networkCreateCmd() *cobra.Command {
	var ipRange string
	cmd := &cobra.Command{
		Use: "create <name>", Short: "Create a private network", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			n, err := network.New(c).Create(context.Background(), args[0], ipRange, nil)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(n)
			}
			fmt.Printf("created network %d (%s) %s\n", n.ID, n.Name, ipRange)
			return nil
		},
	}
	cmd.Flags().StringVar(&ipRange, "ip-range", "10.0.0.0/16", "network IP range (CIDR)")
	return cmd
}

func networkDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id|name>", Aliases: []string{"rm"}, Short: "Delete a private network", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := network.New(c).Delete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("deleted network %s\n", args[0])
			return nil
		},
	}
}

func networkAddSubnetCmd() *cobra.Command {
	var subnetRange, zone string
	cmd := &cobra.Command{
		Use: "add-subnet <net>", Short: "Add a cloud subnet to a network", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := network.New(c).AddSubnet(context.Background(), args[0], subnetRange, zone); err != nil {
				return err
			}
			fmt.Printf("added subnet %s (%s) to network %s\n", subnetRange, zone, args[0])
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&subnetRange, "range", "10.0.0.0/24", "subnet IP range (CIDR)")
	f.StringVar(&zone, "zone", "eu-central", "network zone (e.g. eu-central, us-east, us-west)")
	return cmd
}

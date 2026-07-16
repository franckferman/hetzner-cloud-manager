package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/franckferman/hetzner-cloud-manager/pkg/campaign"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

func init() {
	campaignCmd := &cobra.Command{
		Use:     "campaign",
		Aliases: []string{"camp"},
		Short:   "Deploy and tear down full engagement server stacks",
	}
	campaignCmd.AddCommand(campaignDeployCmd(), campaignDestroyCmd())
	rootCmd.AddCommand(campaignCmd)
}

func campaignDeployCmd() *cobra.Command {
	var (
		spec         campaign.Spec
		labels       []string
		userDataFile string
	)
	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Provision N servers sharing one config under a campaign label",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			lbls, err := campaignParseLabels(labels)
			if err != nil {
				return err
			}
			spec.Labels = lbls
			if userDataFile != "" {
				b, err := os.ReadFile(userDataFile)
				if err != nil {
					return err
				}
				spec.UserData = string(b)
			}
			// Deploy returns created servers even on partial failure -> report them.
			srvs, derr := campaign.New(c).Deploy(context.Background(), spec)
			if len(srvs) > 0 {
				if isJSON() {
					if err := printJSON(srvs); err != nil {
						return err
					}
				} else {
					campaignPrintServers(srvs)
				}
			}
			return derr
		},
	}
	f := cmd.Flags()
	f.StringVar(&spec.Prefix, "prefix", "", "name prefix; servers named <prefix>-<n> (required)")
	f.IntVar(&spec.Count, "count", 1, "number of servers to provision")
	f.StringVar(&spec.ServerType, "type", "cx22", "server type (e.g. cx22, cpx11)")
	f.StringVar(&spec.Image, "image", "debian-12", "image name or ID")
	f.StringVar(&spec.Location, "location", "", "location (e.g. nbg1, fsn1, hel1)")
	f.StringArrayVar(&spec.SSHKeys, "ssh-key", nil, "SSH key name or ID (repeatable)")
	f.StringArrayVar(&spec.Firewalls, "firewall", nil, "apply firewall (repeatable)")
	f.StringArrayVar(&spec.Networks, "network", nil, "attach to private network (repeatable)")
	f.StringVar(&userDataFile, "user-data-file", "", "cloud-init user data from file")
	f.StringArrayVar(&labels, "label", nil, "extra label k=v (repeatable)")
	f.BoolVar(&spec.Wait, "wait", false, "wait until each server is running")
	cmd.MarkFlagRequired("prefix")
	return cmd
}

func campaignDestroyCmd() *cobra.Command {
	var label string
	cmd := &cobra.Command{
		Use:   "destroy",
		Short: "Delete every server matching a label selector",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			n, err := campaign.New(c).Destroy(context.Background(), label)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(map[string]any{"deleted": n})
			}
			fmt.Printf("deleted %d server(s) matching %s\n", n, label)
			return nil
		},
	}
	cmd.Flags().StringVar(&label, "label", "", "label selector k=v of servers to destroy (required)")
	cmd.MarkFlagRequired("label")
	return cmd
}

// campaignParseLabels turns repeatable k=v flags into a label map.
func campaignParseLabels(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	m := make(map[string]string, len(pairs))
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("invalid label %q (want k=v)", p)
		}
		m[k] = v
	}
	return m, nil
}

// campaignPrintServers renders a deployed campaign as a table.
func campaignPrintServers(srvs []*hcloud.Server) {
	rows := make([][]string, 0, len(srvs))
	for _, s := range srvs {
		ip := "-"
		if s.PublicNet.IPv4.IP != nil {
			ip = s.PublicNet.IPv4.IP.String()
		}
		rows = append(rows, []string{
			strconv.FormatInt(s.ID, 10), s.Name, string(s.Status), ip,
		})
	}
	printTable([]string{"ID", "NAME", "STATUS", "IPv4"}, rows)
}

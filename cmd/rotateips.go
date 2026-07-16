package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/franckferman/hetzner-cloud-manager/pkg/floatingip"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

func init() {
	var (
		label string
		typ   string
	)
	rotateIPsCmd := &cobra.Command{
		Use:   "rotate-ips",
		Short: "Rotate (burn) the floating IPs of labelled servers",
		Long: `For each server matching --label, provision a fresh floating IP,
assign it, then unassign and delete the server's previously assigned floating
IP(s) so the burned source addresses can no longer be used.`,
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			return rotateRun(context.Background(), c, label, typ)
		},
	}
	f := rotateIPsCmd.Flags()
	f.StringVar(&label, "label", "", "label selector k=v of servers whose IPs to rotate (required)")
	f.StringVar(&typ, "type", "ipv4", "floating IP type: ipv4|ipv6")
	rotateIPsCmd.MarkFlagRequired("label")
	rootCmd.AddCommand(rotateIPsCmd)
}

// rotateResult records one server's rotation outcome.
type rotateResult struct {
	Server string   `json:"server"`
	NewIP  string   `json:"new_ip"`
	Burned []string `json:"burned"`
}

func rotateRun(ctx context.Context, c *hcloud.Client, label, typ string) error {
	srvs, err := c.Server.AllWithOpts(ctx, hcloud.ServerListOpts{
		ListOpts: hcloud.ListOpts{LabelSelector: label},
	})
	if err != nil {
		return err
	}
	if len(srvs) == 0 {
		return fmt.Errorf("no servers match label %q", label)
	}

	// Index currently-assigned floating IPs by server ID (the ones to burn).
	fips, err := c.FloatingIP.All(ctx)
	if err != nil {
		return err
	}
	assigned := map[int64][]*hcloud.FloatingIP{}
	for _, fip := range fips {
		if fip.Server != nil {
			assigned[fip.Server.ID] = append(assigned[fip.Server.ID], fip)
		}
	}

	fsvc := floatingip.New(c)
	results := make([]rotateResult, 0, len(srvs))
	for _, srv := range srvs {
		loc := ""
		if srv.Datacenter != nil && srv.Datacenter.Location != nil {
			loc = srv.Datacenter.Location.Name
		}
		srvID := strconv.FormatInt(srv.ID, 10)

		fresh, err := fsvc.Create(ctx, typ, loc, "rotate:"+srv.Name)
		if err != nil {
			return fmt.Errorf("%s: create floating IP: %w", srv.Name, err)
		}
		freshID := strconv.FormatInt(fresh.ID, 10)
		if err := fsvc.Assign(ctx, freshID, srvID); err != nil {
			return fmt.Errorf("%s: assign %s: %w", srv.Name, fresh.IP, err)
		}

		res := rotateResult{Server: srv.Name, NewIP: fresh.IP.String()}
		for _, old := range assigned[srv.ID] {
			oldID := strconv.FormatInt(old.ID, 10)
			if err := fsvc.Unassign(ctx, oldID); err != nil {
				return fmt.Errorf("%s: unassign %s: %w", srv.Name, old.IP, err)
			}
			if err := fsvc.Delete(ctx, oldID); err != nil {
				return fmt.Errorf("%s: delete %s: %w", srv.Name, old.IP, err)
			}
			res.Burned = append(res.Burned, old.IP.String())
		}
		results = append(results, res)
	}

	if isJSON() {
		return printJSON(results)
	}
	rows := make([][]string, 0, len(results))
	for _, r := range results {
		burned := "-"
		if len(r.Burned) > 0 {
			burned = strings.Join(r.Burned, ",")
		}
		rows = append(rows, []string{r.Server, r.NewIP, burned})
	}
	printTable([]string{"SERVER", "NEW-IP", "BURNED"}, rows)
	return nil
}

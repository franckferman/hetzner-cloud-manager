package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/franckferman/hetzner-cloud-manager/pkg/firewall"
	"github.com/franckferman/hetzner-cloud-manager/pkg/floatingip"
	"github.com/franckferman/hetzner-cloud-manager/pkg/network"
	"github.com/franckferman/hetzner-cloud-manager/pkg/server"
	"github.com/franckferman/hetzner-cloud-manager/pkg/snapshot"
	"github.com/franckferman/hetzner-cloud-manager/pkg/volume"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

// auditReport is the full project inventory + rough monthly cost estimate.
type auditReport struct {
	Servers             []*hcloud.Server     `json:"servers"`
	Volumes             []*hcloud.Volume     `json:"volumes"`
	FloatingIPs         []*hcloud.FloatingIP `json:"floating_ips"`
	Firewalls           []*hcloud.Firewall   `json:"firewalls"`
	Networks            []*hcloud.Network    `json:"networks"`
	Snapshots           []*hcloud.Image      `json:"snapshots"`
	EstimatedMonthlyEUR float64              `json:"estimated_monthly_eur"`
}

func init() {
	rootCmd.AddCommand(auditCmd())
}

func auditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "audit",
		Short: "Inventory every project resource + rough monthly cost estimate",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			rep, err := auditGather(context.Background(), c)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(rep)
			}
			auditPrint(rep)
			return nil
		},
	}
}

// auditGather runs every resource List, then totals the monthly cost.
func auditGather(ctx context.Context, c *hcloud.Client) (*auditReport, error) {
	var rep auditReport
	var err error
	if rep.Servers, err = server.New(c).List(ctx); err != nil {
		return nil, err
	}
	if rep.Volumes, err = volume.New(c).List(ctx); err != nil {
		return nil, err
	}
	if rep.FloatingIPs, err = floatingip.New(c).List(ctx); err != nil {
		return nil, err
	}
	if rep.Firewalls, err = firewall.New(c).List(ctx); err != nil {
		return nil, err
	}
	if rep.Networks, err = network.New(c).List(ctx); err != nil {
		return nil, err
	}
	if rep.Snapshots, err = snapshot.New(c).List(ctx); err != nil {
		return nil, err
	}
	rep.EstimatedMonthlyEUR = auditCost(rep.Servers)
	return &rep, nil
}

// auditCost sums each server's monthly gross (for its own location) in EUR.
func auditCost(srvs []*hcloud.Server) float64 {
	var total float64
	for _, s := range srvs {
		if v, ok := auditServerCost(s); ok {
			total += v
		}
	}
	return total
}

// auditServerCost returns a server's monthly gross for its location.
func auditServerCost(s *hcloud.Server) (float64, bool) {
	loc := s.Datacenter.Location.Name
	for _, p := range s.ServerType.Pricings {
		if p.Location != nil && p.Location.Name == loc {
			if v, err := strconv.ParseFloat(p.Monthly.Gross, 64); err == nil {
				return v, true
			}
		}
	}
	return 0, false
}

// auditServerRow builds one servers-detail row (ID, NAME, STATUS, IPv4, TYPE, LOCATION).
func auditServerRow(s *hcloud.Server) []string {
	ip := "-"
	if s.PublicNet.IPv4.IP != nil {
		ip = s.PublicNet.IPv4.IP.String()
	}
	return []string{
		strconv.FormatInt(s.ID, 10), s.Name, string(s.Status), ip,
		s.ServerType.Name, s.Datacenter.Location.Name,
	}
}

// auditVolumeGB totals volume sizes (GB).
func auditVolumeGB(vols []*hcloud.Volume) int {
	var gb int
	for _, v := range vols {
		gb += v.Size
	}
	return gb
}

// auditPrint renders the summary counts, the servers detail table, then totals.
func auditPrint(rep *auditReport) {
	printTable([]string{"RESOURCE", "COUNT"}, [][]string{
		{"servers", strconv.Itoa(len(rep.Servers))},
		{"volumes", strconv.Itoa(len(rep.Volumes))},
		{"floating_ips", strconv.Itoa(len(rep.FloatingIPs))},
		{"firewalls", strconv.Itoa(len(rep.Firewalls))},
		{"networks", strconv.Itoa(len(rep.Networks))},
		{"snapshots", strconv.Itoa(len(rep.Snapshots))},
	})
	fmt.Println()

	rows := make([][]string, 0, len(rep.Servers))
	for _, s := range rep.Servers {
		rows = append(rows, auditServerRow(s))
	}
	printTable([]string{"ID", "NAME", "STATUS", "IPv4", "TYPE", "LOCATION"}, rows)
	fmt.Println()

	cost := "-" // unavailable -> no matching pricing on any server
	if rep.EstimatedMonthlyEUR > 0 {
		cost = fmt.Sprintf("€%.2f", rep.EstimatedMonthlyEUR)
	}
	fmt.Printf("volume storage: %d GB\n", auditVolumeGB(rep.Volumes))
	fmt.Printf("estimated monthly cost: %s\n", cost)
}

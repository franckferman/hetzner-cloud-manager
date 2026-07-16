package cmd

import (
	"context"

	"github.com/franckferman/hetzner-cloud-manager/pkg/location"
	"github.com/spf13/cobra"
)

func init() {
	locationCmd := &cobra.Command{
		Use:     "location",
		Aliases: []string{"loc", "region"},
		Short:   "List available locations (regions)",
	}

	locationCmd.AddCommand(locationListCmd())
	rootCmd.AddCommand(locationCmd)
}

func locationListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List locations",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			locs, err := location.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(locs)
			}
			rows := make([][]string, 0, len(locs))
			for _, l := range locs {
				rows = append(rows, []string{
					l.Name,
					l.City,
					l.Country,
					string(l.NetworkZone),
				})
			}
			printTable([]string{"NAME", "CITY", "COUNTRY", "NETWORK-ZONE"}, rows)
			return nil
		},
	}
}

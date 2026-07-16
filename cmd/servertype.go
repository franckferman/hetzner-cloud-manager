package cmd

import (
	"context"
	"strconv"

	"github.com/franckferman/hetzner-cloud-manager/pkg/servertype"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

// monthlyPrice returns a server type's gross monthly price formatted to two
// decimals, or "-" when no pricing is available.
func monthlyPrice(st *hcloud.ServerType) string {
	if len(st.Pricings) == 0 {
		return "-"
	}
	gross := st.Pricings[0].Monthly.Gross
	if gross == "" {
		return "-"
	}
	if f, err := strconv.ParseFloat(gross, 64); err == nil {
		return strconv.FormatFloat(f, 'f', 2, 64)
	}
	return gross
}

func init() {
	serverTypeCmd := &cobra.Command{
		Use:     "server-type",
		Aliases: []string{"type", "types"},
		Short:   "List available server types (VPS plans)",
	}

	serverTypeCmd.AddCommand(serverTypeListCmd())
	rootCmd.AddCommand(serverTypeCmd)
}

func serverTypeListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List server types",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			types, err := servertype.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(types)
			}
			rows := make([][]string, 0, len(types))
			for _, t := range types {
				rows = append(rows, []string{
					t.Name,
					strconv.Itoa(t.Cores),
					strconv.FormatFloat(float64(t.Memory), 'g', -1, 32),
					strconv.Itoa(t.Disk),
					string(t.Architecture),
					monthlyPrice(t),
				})
			}
			printTable([]string{"NAME", "CORES", "MEMORY-GB", "DISK-GB", "ARCH", "€/mo"}, rows)
			return nil
		},
	}
}

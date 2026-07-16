package cmd

import (
	"context"
	"strconv"

	"github.com/franckferman/hetzner-cloud-manager/pkg/image"
	"github.com/spf13/cobra"
)

func init() {
	imageCmd := &cobra.Command{
		Use:     "image",
		Aliases: []string{"img"},
		Short:   "List available system images (OS)",
	}

	imageCmd.AddCommand(imageListCmd())
	rootCmd.AddCommand(imageCmd)
}

func imageListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List system images",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			imgs, err := image.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(imgs)
			}
			rows := make([][]string, 0, len(imgs))
			for _, i := range imgs {
				rows = append(rows, []string{
					strconv.FormatInt(i.ID, 10),
					i.Name,
					i.Description,
					string(i.Architecture),
				})
			}
			printTable([]string{"ID", "NAME", "DESCRIPTION", "ARCH"}, rows)
			return nil
		},
	}
}

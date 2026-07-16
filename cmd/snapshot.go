package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/franckferman/hetzner-cloud-manager/pkg/snapshot"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

// fromServer returns the name of the server a snapshot was created from, or "-".
func fromServer(i *hcloud.Image) string {
	if i.CreatedFrom != nil {
		return i.CreatedFrom.Name
	}
	return "-"
}

func init() {
	snapshotCmd := &cobra.Command{
		Use:     "snapshot",
		Aliases: []string{"snap"},
		Short:   "Manage server snapshots",
	}

	snapshotCmd.AddCommand(
		snapshotListCmd(),
		snapshotGetCmd(),
		snapshotCreateCmd(),
		snapshotDeleteCmd(),
	)
	rootCmd.AddCommand(snapshotCmd)
}

func snapshotListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List snapshots",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			imgs, err := snapshot.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(imgs)
			}
			rows := make([][]string, 0, len(imgs))
			for _, i := range imgs {
				rows = append(rows, []string{
					strconv.FormatInt(i.ID, 10), i.Description,
					fmt.Sprintf("%.1f GB", i.ImageSize),
					i.Created.Format("2006-01-02 15:04"), fromServer(i),
				})
			}
			printTable([]string{"ID", "DESCRIPTION", "SIZE", "CREATED", "FROM-SERVER"}, rows)
			return nil
		},
	}
}

func snapshotGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id>", Short: "Show a snapshot", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			i, err := snapshot.New(c).Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(i)
			}
			printTable([]string{"FIELD", "VALUE"}, [][]string{
				{"ID", strconv.FormatInt(i.ID, 10)}, {"Description", i.Description},
				{"Status", string(i.Status)}, {"Size", fmt.Sprintf("%.1f GB", i.ImageSize)},
				{"Created", i.Created.Format("2006-01-02 15:04")}, {"From-Server", fromServer(i)},
			})
			return nil
		},
	}
}

func snapshotCreateCmd() *cobra.Command {
	var description string
	cmd := &cobra.Command{
		Use: "create <server>", Short: "Create a snapshot of a server", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			i, err := snapshot.New(c).Create(context.Background(), args[0], description)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(i)
			}
			fmt.Printf("created snapshot %d from server %s\n", i.ID, args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&description, "description", "", "snapshot description")
	return cmd
}

func snapshotDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id>", Aliases: []string{"rm"}, Short: "Delete a snapshot", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := snapshot.New(c).Delete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("deleted snapshot %s\n", args[0])
			return nil
		},
	}
}

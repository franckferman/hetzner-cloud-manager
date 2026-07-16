package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/franckferman/hetzner-cloud-manager/pkg/volume"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

// volServerName returns a volume's attached server name, or "-" when detached.
func volServerName(v *hcloud.Volume) string {
	if v.Server != nil {
		return strconv.FormatInt(v.Server.ID, 10)
	}
	return "-"
}

// volLocationName returns a volume's location name, or "-" when unknown.
func volLocationName(v *hcloud.Volume) string {
	if v.Location != nil {
		return v.Location.Name
	}
	return "-"
}

func init() {
	volumeCmd := &cobra.Command{
		Use:     "volume",
		Aliases: []string{"vol"},
		Short:   "Manage block-storage volumes",
	}

	volumeCmd.AddCommand(
		volumeListCmd(),
		volumeGetCmd(),
		volumeCreateCmd(),
		volumeDeleteCmd(),
		volumeAttachCmd(),
		volumeDetachCmd(),
	)
	rootCmd.AddCommand(volumeCmd)
}

func volumeListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List volumes",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			vols, err := volume.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(vols)
			}
			rows := make([][]string, 0, len(vols))
			for _, v := range vols {
				rows = append(rows, []string{
					strconv.FormatInt(v.ID, 10), v.Name,
					strconv.Itoa(v.Size) + "G", volLocationName(v), volServerName(v),
				})
			}
			printTable([]string{"ID", "NAME", "SIZE", "LOCATION", "SERVER"}, rows)
			return nil
		},
	}
}

func volumeGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id|name>", Short: "Show a volume", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			v, err := volume.New(c).Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(v)
			}
			printTable([]string{"FIELD", "VALUE"}, [][]string{
				{"ID", strconv.FormatInt(v.ID, 10)}, {"Name", v.Name},
				{"Status", string(v.Status)}, {"Size", strconv.Itoa(v.Size) + "G"},
				{"Location", volLocationName(v)}, {"Server", volServerName(v)},
				{"Device", v.LinuxDevice},
			})
			return nil
		},
	}
}

func volumeCreateCmd() *cobra.Command {
	var size int
	var location string
	cmd := &cobra.Command{
		Use: "create <name>", Short: "Create a volume", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			v, err := volume.New(c).Create(context.Background(), args[0], size, location, nil)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(v)
			}
			fmt.Printf("created volume %d (%s)\n", v.ID, v.Name)
			return nil
		},
	}
	f := cmd.Flags()
	f.IntVar(&size, "size", 10, "volume size in GB")
	f.StringVar(&location, "location", "nbg1", "location (e.g. nbg1, fsn1, hel1)")
	return cmd
}

func volumeDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id|name>", Aliases: []string{"rm"}, Short: "Delete a volume", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := volume.New(c).Delete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("deleted volume %s\n", args[0])
			return nil
		},
	}
}

func volumeAttachCmd() *cobra.Command {
	return &cobra.Command{
		Use: "attach <vol> <server>", Short: "Attach a volume to a server", Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := volume.New(c).Attach(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("attached volume %s to server %s\n", args[0], args[1])
			return nil
		},
	}
}

func volumeDetachCmd() *cobra.Command {
	return &cobra.Command{
		Use: "detach <vol>", Short: "Detach a volume from its server", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := volume.New(c).Detach(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("detached volume %s\n", args[0])
			return nil
		},
	}
}

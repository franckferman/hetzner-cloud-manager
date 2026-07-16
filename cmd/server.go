package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/franckferman/hetzner-cloud-manager/pkg/server"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/spf13/cobra"
)

// imageName returns a server's image name, or "-" when unknown.
func imageName(s *hcloud.Server) string {
	if s.Image != nil {
		return s.Image.Name
	}
	return "-"
}

func init() {
	serverCmd := &cobra.Command{
		Use:     "server",
		Aliases: []string{"srv", "s"},
		Short:   "Manage cloud servers (VPS)",
	}

	serverCmd.AddCommand(
		serverListCmd(),
		serverGetCmd(),
		serverCreateCmd(),
		serverDeleteCmd(),
		serverPowerCmd("on", "poweron", "Power on a server"),
		serverPowerCmd("off", "poweroff", "Power off (hard stop) a server"),
		serverPowerCmd("reboot", "reboot", "Soft-reboot a server"),
		serverPowerCmd("reset", "reset", "Hard-reset a server"),
		serverRebuildCmd(),
	)
	rootCmd.AddCommand(serverCmd)
}

func serverListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List servers",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			srvs, err := server.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(srvs)
			}
			rows := make([][]string, 0, len(srvs))
			for _, s := range srvs {
				ip := "-"
				if s.PublicNet.IPv4.IP != nil {
					ip = s.PublicNet.IPv4.IP.String()
				}
				rows = append(rows, []string{
					strconv.FormatInt(s.ID, 10), s.Name, string(s.Status), ip,
					s.ServerType.Name, s.Datacenter.Location.Name,
				})
			}
			printTable([]string{"ID", "NAME", "STATUS", "IPv4", "TYPE", "LOCATION"}, rows)
			return nil
		},
	}
}

func serverGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id|name>", Short: "Show a server", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			s, err := server.New(c).Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(s)
			}
			ip := "-"
			if s.PublicNet.IPv4.IP != nil {
				ip = s.PublicNet.IPv4.IP.String()
			}
			printTable([]string{"FIELD", "VALUE"}, [][]string{
				{"ID", strconv.FormatInt(s.ID, 10)}, {"Name", s.Name},
				{"Status", string(s.Status)}, {"IPv4", ip}, {"Type", s.ServerType.Name},
				{"Location", s.Datacenter.Location.Name}, {"Image", imageName(s)},
			})
			return nil
		},
	}
}

func serverCreateCmd() *cobra.Command {
	var opts server.CreateOptions
	var sshKeys []string
	var userDataFile string
	cmd := &cobra.Command{
		Use: "create <name>", Short: "Create a server", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			opts.Name = args[0]
			opts.SSHKeys = sshKeys
			if userDataFile != "" {
				b, err := os.ReadFile(userDataFile)
				if err != nil {
					return err
				}
				opts.UserData = string(b)
			}
			s, rootPw, err := server.New(c).Create(context.Background(), opts)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(map[string]any{"server": s, "root_password": rootPw})
			}
			fmt.Printf("created server %d (%s)\n", s.ID, s.Name)
			if rootPw != "" {
				fmt.Printf("root password: %s\n", rootPw)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.ServerType, "type", "cx22", "server type (e.g. cx22, cpx11)")
	f.StringVar(&opts.Image, "image", "debian-12", "image name or ID")
	f.StringVar(&opts.Location, "location", "", "location (e.g. nbg1, fsn1, hel1)")
	f.StringArrayVar(&sshKeys, "ssh-key", nil, "SSH key name or ID (repeatable)")
	f.StringVar(&opts.UserData, "user-data", "", "cloud-init user data (inline)")
	f.StringVar(&userDataFile, "user-data-file", "", "cloud-init user data from file")
	f.StringArrayVar(&opts.Networks, "network", nil, "attach to private network (repeatable)")
	f.StringArrayVar(&opts.Firewalls, "firewall", nil, "apply firewall (repeatable)")
	f.BoolVar(&opts.NoIPv4, "no-ipv4", false, "provision without a public IPv4 (IPv6-only)")
	f.BoolVar(&opts.Start, "start", true, "start the server after creation")
	return cmd
}

func serverDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id|name>", Aliases: []string{"rm"}, Short: "Delete a server", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := server.New(c).Delete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("deleted server %s\n", args[0])
			return nil
		},
	}
}

func serverPowerCmd(action, use, short string) *cobra.Command {
	return &cobra.Command{
		Use: use + " <id|name>", Short: short, Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			svc := server.New(c)
			switch action {
			case "on":
				err = svc.PowerOn(context.Background(), args[0])
			case "off":
				err = svc.PowerOff(context.Background(), args[0])
			case "reboot":
				err = svc.Reboot(context.Background(), args[0])
			case "reset":
				err = svc.Reset(context.Background(), args[0])
			}
			if err != nil {
				return err
			}
			fmt.Printf("%s: %s ok\n", use, args[0])
			return nil
		},
	}
}

func serverRebuildCmd() *cobra.Command {
	var image string
	cmd := &cobra.Command{
		Use: "rebuild <id|name>", Short: "Reinstall a server from an image (keeps IPs)", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := server.New(c).Rebuild(context.Background(), args[0], image); err != nil {
				return err
			}
			fmt.Printf("rebuilt server %s from %s\n", args[0], image)
			return nil
		},
	}
	cmd.Flags().StringVar(&image, "image", "debian-12", "image name or ID to rebuild from")
	cmd.MarkFlagRequired("image")
	return cmd
}

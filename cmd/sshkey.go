package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/franckferman/hetzner-cloud-manager/pkg/sshkey"
	"github.com/spf13/cobra"
)

var sshKeyCmd = &cobra.Command{
	Use:     "ssh-key",
	Aliases: []string{"sshkey", "key"},
	Short:   "Manage SSH keys",
}

func init() {
	sshKeyCmd.AddCommand(
		sshKeyListCmd(),
		sshKeyGetCmd(),
		sshKeyAddCmd(),
		sshKeyDeleteCmd(),
	)
	rootCmd.AddCommand(sshKeyCmd)
}

func sshKeyListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Aliases: []string{"ls"}, Short: "List SSH keys",
		RunE: func(_ *cobra.Command, _ []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			keys, err := sshkey.New(c).List(context.Background())
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(keys)
			}
			rows := make([][]string, 0, len(keys))
			for _, k := range keys {
				rows = append(rows, []string{
					strconv.FormatInt(k.ID, 10), k.Name, k.Fingerprint,
				})
			}
			printTable([]string{"ID", "NAME", "FINGERPRINT"}, rows)
			return nil
		},
	}
}

func sshKeyGetCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get <id|name>", Short: "Show an SSH key", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			k, err := sshkey.New(c).Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(k)
			}
			printTable([]string{"FIELD", "VALUE"}, [][]string{
				{"ID", strconv.FormatInt(k.ID, 10)}, {"Name", k.Name},
				{"Fingerprint", k.Fingerprint}, {"PublicKey", k.PublicKey},
			})
			return nil
		},
	}
}

func sshKeyAddCmd() *cobra.Command {
	var publicKey, publicKeyFile string
	cmd := &cobra.Command{
		Use: "add <name>", Short: "Add an SSH key", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if publicKeyFile != "" {
				b, err := os.ReadFile(publicKeyFile)
				if err != nil {
					return err
				}
				publicKey = string(b)
			}
			publicKey = strings.TrimSpace(publicKey)
			if publicKey == "" {
				return fmt.Errorf("provide --public-key or --public-key-file")
			}
			k, err := sshkey.New(c).Add(context.Background(), args[0], publicKey, nil)
			if err != nil {
				return err
			}
			if isJSON() {
				return printJSON(k)
			}
			fmt.Printf("added ssh key %d (%s)\n", k.ID, k.Name)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&publicKey, "public-key", "", "public key material (inline)")
	f.StringVar(&publicKeyFile, "public-key-file", "", "public key from file")
	return cmd
}

func sshKeyDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <id|name>", Aliases: []string{"rm"}, Short: "Delete an SSH key", Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}
			if err := sshkey.New(c).Delete(context.Background(), args[0]); err != nil {
				return err
			}
			fmt.Printf("deleted ssh key %s\n", args[0])
			return nil
		},
	}
}

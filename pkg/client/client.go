// Package client builds an authenticated Hetzner Cloud API client.
// It can be imported independently of the CLI.
package client

import (
	"fmt"
	"os"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// TokenEnv is the environment variable holding the Hetzner Cloud API token.
const TokenEnv = "HCLOUD_TOKEN"

// New returns an authenticated *hcloud.Client using the token from opts, or
// falling back to the HCLOUD_TOKEN environment variable.
func New(token string) (*hcloud.Client, error) {
	if token == "" {
		token = os.Getenv(TokenEnv)
	}
	if token == "" {
		return nil, fmt.Errorf("no API token: set %s or pass --token", TokenEnv)
	}
	return hcloud.NewClient(
		hcloud.WithToken(token),
		hcloud.WithApplication("hetzner-cloud-manager", ""),
	), nil
}

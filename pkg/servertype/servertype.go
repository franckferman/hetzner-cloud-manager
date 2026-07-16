// Package servertype wraps the Hetzner Cloud Server Types catalog API.
// It can be imported independently of the CLI.
package servertype

import (
	"context"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes read-only Server Type operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new Server Type Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all server types offered by Hetzner Cloud.
func (s *Service) List(ctx context.Context) ([]*hcloud.ServerType, error) {
	return s.client.ServerType.All(ctx)
}

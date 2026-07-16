// Package location wraps the Hetzner Cloud Locations catalog API.
// It can be imported independently of the CLI.
package location

import (
	"context"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes read-only Location operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new Location Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all locations (regions) available in Hetzner Cloud.
func (s *Service) List(ctx context.Context) ([]*hcloud.Location, error) {
	return s.client.Location.All(ctx)
}

// Package image wraps the Hetzner Cloud Images catalog API.
// It can be imported independently of the CLI.
package image

import (
	"context"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes read-only Image operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new Image Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all system images (the OS images provided by Hetzner);
// snapshots, backups and app images are excluded.
func (s *Service) List(ctx context.Context) ([]*hcloud.Image, error) {
	return s.client.Image.AllWithOpts(ctx, hcloud.ImageListOpts{
		Type: []hcloud.ImageType{hcloud.ImageTypeSystem},
	})
}

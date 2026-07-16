// Package snapshot wraps the Hetzner Cloud snapshots API. On Hetzner a snapshot
// is an image of type "snapshot"; this package filters to that type.
// It can be imported independently of the CLI.
package snapshot

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes snapshot operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new snapshot Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all snapshots on the project (images of type snapshot).
func (s *Service) List(ctx context.Context) ([]*hcloud.Image, error) {
	return s.client.Image.AllWithOpts(ctx, hcloud.ImageListOpts{
		Type: []hcloud.ImageType{hcloud.ImageTypeSnapshot},
	})
}

// Get resolves a snapshot by numeric ID.
func (s *Service) Get(ctx context.Context, id string) (*hcloud.Image, error) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid snapshot ID %q: %w", id, err)
	}
	img, _, err := s.client.Image.GetByID(ctx, n)
	if err != nil {
		return nil, err
	}
	if img == nil {
		return nil, fmt.Errorf("snapshot %q not found", id)
	}
	return img, nil
}

// Create snapshots a server (resolved by numeric ID or name) and returns the
// created snapshot image.
func (s *Service) Create(ctx context.Context, serverIDorName, description string) (*hcloud.Image, error) {
	srv, err := s.resolveServer(ctx, serverIDorName)
	if err != nil {
		return nil, err
	}
	opts := &hcloud.ServerCreateImageOpts{Type: hcloud.ImageTypeSnapshot}
	if description != "" {
		opts.Description = &description
	}
	res, _, err := s.client.Server.CreateImage(ctx, srv, opts)
	if err != nil {
		return nil, err
	}
	return res.Image, nil
}

// Delete removes a snapshot by numeric ID.
func (s *Service) Delete(ctx context.Context, id string) error {
	img, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	_, err = s.client.Image.Delete(ctx, img)
	return err
}

// resolveServer resolves a server by numeric ID or by name.
func (s *Service) resolveServer(ctx context.Context, idOrName string) (*hcloud.Server, error) {
	if id, err := strconv.ParseInt(idOrName, 10, 64); err == nil {
		if srv, _, err := s.client.Server.GetByID(ctx, id); err == nil && srv != nil {
			return srv, nil
		}
	}
	srv, _, err := s.client.Server.GetByName(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	if srv == nil {
		return nil, fmt.Errorf("server %q not found", idOrName)
	}
	return srv, nil
}

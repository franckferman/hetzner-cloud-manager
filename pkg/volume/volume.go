// Package volume wraps the Hetzner Cloud Volumes API (block storage).
// It can be imported independently of the CLI.
package volume

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes Volume operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new Volume Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all volumes on the project.
func (s *Service) List(ctx context.Context) ([]*hcloud.Volume, error) {
	return s.client.Volume.All(ctx)
}

// Get resolves a volume by numeric ID or by name.
func (s *Service) Get(ctx context.Context, idOrName string) (*hcloud.Volume, error) {
	if id, err := strconv.ParseInt(idOrName, 10, 64); err == nil {
		if vol, _, err := s.client.Volume.GetByID(ctx, id); err == nil && vol != nil {
			return vol, nil
		}
	}
	vol, _, err := s.client.Volume.GetByName(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	if vol == nil {
		return nil, fmt.Errorf("volume %q not found", idOrName)
	}
	return vol, nil
}

// Create provisions a new volume in the given location. A volume needs a
// Location or a Server; here we pin it to a Location.
func (s *Service) Create(ctx context.Context, name string, size int, location string, labels map[string]string) (*hcloud.Volume, error) {
	loc, _, err := s.client.Location.GetByName(ctx, location)
	if err != nil {
		return nil, fmt.Errorf("location %q: %w", location, err)
	}
	if loc == nil {
		return nil, fmt.Errorf("location %q not found", location)
	}
	res, _, err := s.client.Volume.Create(ctx, hcloud.VolumeCreateOpts{
		Name:     name,
		Size:     size,
		Location: loc,
		Labels:   labels,
	})
	if err != nil {
		return nil, err
	}
	return res.Volume, nil
}

// Delete removes a volume by ID or name.
func (s *Service) Delete(ctx context.Context, idOrName string) error {
	vol, err := s.Get(ctx, idOrName)
	if err != nil {
		return err
	}
	_, err = s.client.Volume.Delete(ctx, vol)
	return err
}

// Attach attaches a volume to a server, resolving both by ID or name.
func (s *Service) Attach(ctx context.Context, volIDorName, serverIDorName string) error {
	vol, err := s.Get(ctx, volIDorName)
	if err != nil {
		return err
	}
	srv, err := s.resolveServer(ctx, serverIDorName)
	if err != nil {
		return err
	}
	_, _, err = s.client.Volume.Attach(ctx, vol, srv)
	return err
}

// Detach detaches a volume from its server.
func (s *Service) Detach(ctx context.Context, volIDorName string) error {
	vol, err := s.Get(ctx, volIDorName)
	if err != nil {
		return err
	}
	_, _, err = s.client.Volume.Detach(ctx, vol)
	return err
}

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

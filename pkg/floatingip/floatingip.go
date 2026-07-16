// Package floatingip wraps the Hetzner Cloud Floating IPs API.
// Floating IPs can be reassigned between servers on the fly, which makes them
// the primitive behind fast source-IP rotation. It can be imported
// independently of the CLI.
package floatingip

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes Floating IP operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new Floating IP Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all Floating IPs on the project.
func (s *Service) List(ctx context.Context) ([]*hcloud.FloatingIP, error) {
	return s.client.FloatingIP.All(ctx)
}

// Get resolves a Floating IP by numeric ID, name, or description.
// Floating IP names are frequently empty, so description is matched as a
// fallback via a full listing.
func (s *Service) Get(ctx context.Context, idOrName string) (*hcloud.FloatingIP, error) {
	if id, err := strconv.ParseInt(idOrName, 10, 64); err == nil {
		if fip, _, err := s.client.FloatingIP.GetByID(ctx, id); err == nil && fip != nil {
			return fip, nil
		}
	}
	if fip, _, err := s.client.FloatingIP.GetByName(ctx, idOrName); err == nil && fip != nil {
		return fip, nil
	}
	// names are often empty -> fall back to a description/name scan
	fips, err := s.client.FloatingIP.All(ctx)
	if err != nil {
		return nil, err
	}
	for _, fip := range fips {
		if fip.Name == idOrName || fip.Description == idOrName {
			return fip, nil
		}
	}
	return nil, fmt.Errorf("floating IP %q not found", idOrName)
}

// Create provisions a Floating IP of the given type ("ipv4"/"ipv6") in a home
// location, with an optional description.
func (s *Service) Create(ctx context.Context, typ, location, description string) (*hcloud.FloatingIP, error) {
	fipType, err := parseType(typ)
	if err != nil {
		return nil, err
	}
	loc, _, err := s.client.Location.GetByName(ctx, location)
	if err != nil {
		return nil, fmt.Errorf("location %q: %w", location, err)
	}
	if loc == nil {
		return nil, fmt.Errorf("location %q not found", location)
	}
	opts := hcloud.FloatingIPCreateOpts{
		Type:         fipType,
		HomeLocation: loc,
	}
	if description != "" {
		opts.Description = &description
	}
	res, _, err := s.client.FloatingIP.Create(ctx, opts)
	if err != nil {
		return nil, err
	}
	return res.FloatingIP, nil
}

// Delete removes a Floating IP by ID, name, or description.
func (s *Service) Delete(ctx context.Context, idOrName string) error {
	fip, err := s.Get(ctx, idOrName)
	if err != nil {
		return err
	}
	_, err = s.client.FloatingIP.Delete(ctx, fip)
	return err
}

// Assign attaches a Floating IP to a server (the IP-rotation hot path).
func (s *Service) Assign(ctx context.Context, fipID, serverIDorName string) error {
	fip, err := s.Get(ctx, fipID)
	if err != nil {
		return err
	}
	srv, err := s.resolveServer(ctx, serverIDorName)
	if err != nil {
		return err
	}
	_, _, err = s.client.FloatingIP.Assign(ctx, fip, srv)
	return err
}

// Unassign detaches a Floating IP from its currently assigned server.
func (s *Service) Unassign(ctx context.Context, fipID string) error {
	fip, err := s.Get(ctx, fipID)
	if err != nil {
		return err
	}
	_, _, err = s.client.FloatingIP.Unassign(ctx, fip)
	return err
}

// parseType maps a CLI type string to an hcloud.FloatingIPType.
func parseType(typ string) (hcloud.FloatingIPType, error) {
	switch typ {
	case "ipv4", "":
		return hcloud.FloatingIPTypeIPv4, nil
	case "ipv6":
		return hcloud.FloatingIPTypeIPv6, nil
	default:
		return "", fmt.Errorf("invalid floating IP type %q (want ipv4 or ipv6)", typ)
	}
}

// resolveServer resolves a server by numeric ID or by name (mirrors server.Get).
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

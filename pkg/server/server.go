// Package server wraps the Hetzner Cloud Servers API (VPS / cloud servers).
// It can be imported independently of the CLI.
package server

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes Server operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new Server Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all servers on the project.
func (s *Service) List(ctx context.Context) ([]*hcloud.Server, error) {
	return s.client.Server.All(ctx)
}

// Get resolves a server by numeric ID or by name.
func (s *Service) Get(ctx context.Context, idOrName string) (*hcloud.Server, error) {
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

// CreateOptions holds parameters for provisioning a server.
type CreateOptions struct {
	Name       string
	ServerType string   // e.g. "cx22"
	Image      string   // e.g. "debian-12" or an image ID
	Location   string   // e.g. "nbg1" (optional)
	SSHKeys    []string // names or IDs
	UserData   string
	Labels     map[string]string
	Networks   []string // private network names/IDs
	Firewalls  []string // firewall names/IDs
	NoIPv4     bool     // provision without a public IPv4 (IPv6 only)
	Start      bool     // start after create
}

// Create provisions a new server, resolving names to Hetzner resources.
// It returns the created server and the generated root password (empty when
// SSH keys were supplied).
func (s *Service) Create(ctx context.Context, opts CreateOptions) (*hcloud.Server, string, error) {
	st, _, err := s.client.ServerType.GetByName(ctx, opts.ServerType)
	if err != nil {
		return nil, "", fmt.Errorf("server type %q: %w", opts.ServerType, err)
	}
	if st == nil {
		return nil, "", fmt.Errorf("server type %q not found", opts.ServerType)
	}
	img, err := s.resolveImage(ctx, opts.Image, st.Architecture)
	if err != nil {
		return nil, "", err
	}

	start := opts.Start
	create := hcloud.ServerCreateOpts{
		Name:             opts.Name,
		ServerType:       st,
		Image:            img,
		UserData:         opts.UserData,
		Labels:           opts.Labels,
		StartAfterCreate: &start,
	}
	if opts.Location != "" {
		loc, _, err := s.client.Location.GetByName(ctx, opts.Location)
		if err != nil || loc == nil {
			return nil, "", fmt.Errorf("location %q: %w", opts.Location, err)
		}
		create.Location = loc
	}
	for _, k := range opts.SSHKeys {
		key, err := s.resolveSSHKey(ctx, k)
		if err != nil {
			return nil, "", err
		}
		create.SSHKeys = append(create.SSHKeys, key)
	}
	for _, n := range opts.Networks {
		net, _, err := s.client.Network.GetByName(ctx, n)
		if err != nil || net == nil {
			return nil, "", fmt.Errorf("network %q: %w", n, err)
		}
		create.Networks = append(create.Networks, net)
	}
	for _, f := range opts.Firewalls {
		fw, _, err := s.client.Firewall.GetByName(ctx, f)
		if err != nil || fw == nil {
			return nil, "", fmt.Errorf("firewall %q: %w", f, err)
		}
		create.Firewalls = append(create.Firewalls, &hcloud.ServerCreateFirewall{Firewall: *fw})
	}
	if opts.NoIPv4 {
		create.PublicNet = &hcloud.ServerCreatePublicNet{EnableIPv4: false, EnableIPv6: true}
	}

	res, _, err := s.client.Server.Create(ctx, create)
	if err != nil {
		return nil, "", err
	}
	return res.Server, res.RootPassword, nil
}

// Delete removes a server by ID or name.
func (s *Service) Delete(ctx context.Context, idOrName string) error {
	srv, err := s.Get(ctx, idOrName)
	if err != nil {
		return err
	}
	_, _, err = s.client.Server.DeleteWithResult(ctx, srv)
	return err
}

// PowerOn boots a server.
func (s *Service) PowerOn(ctx context.Context, idOrName string) error {
	return s.power(ctx, idOrName, "on")
}

// PowerOff hard-stops a server.
func (s *Service) PowerOff(ctx context.Context, idOrName string) error {
	return s.power(ctx, idOrName, "off")
}

// Reboot soft-reboots a server.
func (s *Service) Reboot(ctx context.Context, idOrName string) error {
	return s.power(ctx, idOrName, "reboot")
}

// Reset hard-resets a server.
func (s *Service) Reset(ctx context.Context, idOrName string) error {
	return s.power(ctx, idOrName, "reset")
}

func (s *Service) power(ctx context.Context, idOrName, action string) error {
	srv, err := s.Get(ctx, idOrName)
	if err != nil {
		return err
	}
	switch action {
	case "on":
		_, _, err = s.client.Server.Poweron(ctx, srv)
	case "off":
		_, _, err = s.client.Server.Poweroff(ctx, srv)
	case "reboot":
		_, _, err = s.client.Server.Reboot(ctx, srv)
	case "reset":
		_, _, err = s.client.Server.Reset(ctx, srv)
	}
	return err
}

// Rebuild reinstalls a server from an image (name or ID), keeping its IPs.
func (s *Service) Rebuild(ctx context.Context, idOrName, image string) error {
	srv, err := s.Get(ctx, idOrName)
	if err != nil {
		return err
	}
	img, err := s.resolveImage(ctx, image, srv.ServerType.Architecture)
	if err != nil {
		return err
	}
	_, _, err = s.client.Server.Rebuild(ctx, srv, hcloud.ServerRebuildOpts{Image: img})
	return err
}

func (s *Service) resolveImage(ctx context.Context, name string, arch hcloud.Architecture) (*hcloud.Image, error) {
	if id, err := strconv.ParseInt(name, 10, 64); err == nil {
		if img, _, err := s.client.Image.GetByID(ctx, id); err == nil && img != nil {
			return img, nil
		}
	}
	img, _, err := s.client.Image.GetByNameAndArchitecture(ctx, name, arch)
	if err != nil {
		return nil, fmt.Errorf("image %q: %w", name, err)
	}
	if img == nil {
		return nil, fmt.Errorf("image %q not found", name)
	}
	return img, nil
}

func (s *Service) resolveSSHKey(ctx context.Context, k string) (*hcloud.SSHKey, error) {
	if id, err := strconv.ParseInt(k, 10, 64); err == nil {
		if key, _, err := s.client.SSHKey.GetByID(ctx, id); err == nil && key != nil {
			return key, nil
		}
	}
	key, _, err := s.client.SSHKey.GetByName(ctx, k)
	if err != nil {
		return nil, fmt.Errorf("ssh key %q: %w", k, err)
	}
	if key == nil {
		return nil, fmt.Errorf("ssh key %q not found", k)
	}
	return key, nil
}

// Package sshkey wraps the Hetzner Cloud SSH Keys API.
// It can be imported independently of the CLI.
package sshkey

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes SSH key operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new SSH key Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all SSH keys on the project.
func (s *Service) List(ctx context.Context) ([]*hcloud.SSHKey, error) {
	return s.client.SSHKey.All(ctx)
}

// Get resolves an SSH key by numeric ID or by name.
func (s *Service) Get(ctx context.Context, idOrName string) (*hcloud.SSHKey, error) {
	if id, err := strconv.ParseInt(idOrName, 10, 64); err == nil {
		if key, _, err := s.client.SSHKey.GetByID(ctx, id); err == nil && key != nil {
			return key, nil
		}
	}
	key, _, err := s.client.SSHKey.GetByName(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	if key == nil {
		return nil, fmt.Errorf("ssh key %q not found", idOrName)
	}
	return key, nil
}

// Add uploads a new SSH key from its public key material.
func (s *Service) Add(ctx context.Context, name, publicKey string, labels map[string]string) (*hcloud.SSHKey, error) {
	key, _, err := s.client.SSHKey.Create(ctx, hcloud.SSHKeyCreateOpts{
		Name:      name,
		PublicKey: publicKey,
		Labels:    labels,
	})
	if err != nil {
		return nil, err
	}
	return key, nil
}

// Delete removes an SSH key by ID or name.
func (s *Service) Delete(ctx context.Context, idOrName string) error {
	key, err := s.Get(ctx, idOrName)
	if err != nil {
		return err
	}
	_, err = s.client.SSHKey.Delete(ctx, key)
	return err
}

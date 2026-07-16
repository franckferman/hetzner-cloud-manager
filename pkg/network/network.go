// Package network wraps the Hetzner Cloud Networks API (private networks).
// It can be imported independently of the CLI.
package network

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes Network operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new Network Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all private networks on the project.
func (s *Service) List(ctx context.Context) ([]*hcloud.Network, error) {
	return s.client.Network.All(ctx)
}

// Get resolves a network by numeric ID or by name.
func (s *Service) Get(ctx context.Context, idOrName string) (*hcloud.Network, error) {
	if id, err := strconv.ParseInt(idOrName, 10, 64); err == nil {
		if nw, _, err := s.client.Network.GetByID(ctx, id); err == nil && nw != nil {
			return nw, nil
		}
	}
	nw, _, err := s.client.Network.GetByName(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	if nw == nil {
		return nil, fmt.Errorf("network %q not found", idOrName)
	}
	return nw, nil
}

// Create provisions a new private network. ipRange is a CIDR (e.g. 10.0.0.0/16).
func (s *Service) Create(ctx context.Context, name, ipRange string, labels map[string]string) (*hcloud.Network, error) {
	_, ipNet, err := net.ParseCIDR(ipRange)
	if err != nil {
		return nil, fmt.Errorf("ip range %q: %w", ipRange, err)
	}
	nw, _, err := s.client.Network.Create(ctx, hcloud.NetworkCreateOpts{
		Name:    name,
		IPRange: ipNet,
		Labels:  labels,
	})
	if err != nil {
		return nil, err
	}
	return nw, nil
}

// Delete removes a network by ID or name.
func (s *Service) Delete(ctx context.Context, idOrName string) error {
	nw, err := s.Get(ctx, idOrName)
	if err != nil {
		return err
	}
	_, err = s.client.Network.Delete(ctx, nw)
	return err
}

// AddSubnet adds a cloud subnet (subnetRange CIDR) to a network in the given
// network zone (e.g. eu-central).
func (s *Service) AddSubnet(ctx context.Context, netIDorName, subnetRange, networkZone string) error {
	nw, err := s.Get(ctx, netIDorName)
	if err != nil {
		return err
	}
	_, ipNet, err := net.ParseCIDR(subnetRange)
	if err != nil {
		return fmt.Errorf("subnet range %q: %w", subnetRange, err)
	}
	_, _, err = s.client.Network.AddSubnet(ctx, nw, hcloud.NetworkAddSubnetOpts{
		Subnet: hcloud.NetworkSubnet{
			Type:        hcloud.NetworkSubnetTypeCloud,
			IPRange:     ipNet,
			NetworkZone: hcloud.NetworkZone(networkZone),
		},
	})
	return err
}

// MembersInfo holds the servers and subnets attached to a network.
type MembersInfo struct {
	Network *hcloud.Network        `json:"network"`
	Servers []*hcloud.Server       `json:"servers"`
	Subnets []hcloud.NetworkSubnet `json:"subnets"`
}

// Members returns the servers and subnets attached to a network.
func (s *Service) Members(ctx context.Context, idOrName string) (*MembersInfo, error) {
	nw, err := s.Get(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	return &MembersInfo{
		Network: nw,
		Servers: nw.Servers,
		Subnets: nw.Subnets,
	}, nil
}

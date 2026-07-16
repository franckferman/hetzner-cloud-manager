// Package firewall wraps the Hetzner Cloud Firewalls API.
// It can be imported independently of the CLI.
//
// Hetzner firewalls are stateful and default-allow outbound traffic, so the
// presets and helpers here only ever emit inbound ("in") rules. An empty rule
// set therefore means "drop all inbound" (default deny).
package firewall

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// Service exposes Firewall operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
}

// New returns a new Firewall Service.
func New(client *hcloud.Client) *Service { return &Service{client: client} }

// List returns all firewalls on the project.
func (s *Service) List(ctx context.Context) ([]*hcloud.Firewall, error) {
	return s.client.Firewall.All(ctx)
}

// Get resolves a firewall by numeric ID or by name.
func (s *Service) Get(ctx context.Context, idOrName string) (*hcloud.Firewall, error) {
	if id, err := strconv.ParseInt(idOrName, 10, 64); err == nil {
		if fw, _, err := s.client.Firewall.GetByID(ctx, id); err == nil && fw != nil {
			return fw, nil
		}
	}
	fw, _, err := s.client.Firewall.GetByName(ctx, idOrName)
	if err != nil {
		return nil, err
	}
	if fw == nil {
		return nil, fmt.Errorf("firewall %q not found", idOrName)
	}
	return fw, nil
}

// Delete removes a firewall by ID or name.
func (s *Service) Delete(ctx context.Context, idOrName string) error {
	fw, err := s.Get(ctx, idOrName)
	if err != nil {
		return err
	}
	_, err = s.client.Firewall.Delete(ctx, fw)
	return err
}

// Create creates a new firewall with the given inbound rules and labels.
// Pass nil/empty rules for a default-deny ("locked") firewall.
func (s *Service) Create(ctx context.Context, name string, rules []hcloud.FirewallRule, labels map[string]string) (*hcloud.Firewall, error) {
	res, _, err := s.client.Firewall.Create(ctx, hcloud.FirewallCreateOpts{
		Name:   name,
		Rules:  rules,
		Labels: labels,
	})
	if err != nil {
		return nil, err
	}
	return res.Firewall, nil
}

// Apply attaches a firewall to a server (ApplyResources with a server resource).
func (s *Service) Apply(ctx context.Context, fwIDorName, serverIDorName string) error {
	fw, srv, err := s.resolvePair(ctx, fwIDorName, serverIDorName)
	if err != nil {
		return err
	}
	_, _, err = s.client.Firewall.ApplyResources(ctx, fw, []hcloud.FirewallResource{serverResource(srv.ID)})
	return err
}

// Detach removes a firewall from a server (RemoveResources with a server resource).
func (s *Service) Detach(ctx context.Context, fwIDorName, serverIDorName string) error {
	fw, srv, err := s.resolvePair(ctx, fwIDorName, serverIDorName)
	if err != nil {
		return err
	}
	_, _, err = s.client.Firewall.RemoveResources(ctx, fw, []hcloud.FirewallResource{serverResource(srv.ID)})
	return err
}

// resolvePair looks up both the firewall and the target server.
func (s *Service) resolvePair(ctx context.Context, fwIDorName, serverIDorName string) (*hcloud.Firewall, *hcloud.Server, error) {
	fw, err := s.Get(ctx, fwIDorName)
	if err != nil {
		return nil, nil, err
	}
	srv, err := s.resolveServer(ctx, serverIDorName)
	if err != nil {
		return nil, nil, err
	}
	return fw, srv, nil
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

func serverResource(id int64) hcloud.FirewallResource {
	return hcloud.FirewallResource{
		Type:   hcloud.FirewallResourceTypeServer,
		Server: &hcloud.FirewallResourceServer{ID: id},
	}
}

// presets maps a preset name to its inbound rule set. Outbound is left
// default-allow (Hetzner behaviour), so only "in" rules are defined.
var presets = map[string][]hcloud.FirewallRule{
	// ssh-only: SSH from anywhere, nothing else.
	"ssh-only": {inTCP("22", "SSH")},
	// web: SSH + HTTP + HTTPS.
	"web": {inTCP("22", "SSH"), inTCP("80", "HTTP"), inTCP("443", "HTTPS")},
	// c2-https: HTTPS only, for a red-team beacon/redirector (no SSH exposed).
	"c2-https": {inTCP("443", "C2 HTTPS beacon")},
	// locked: no inbound rules -> default-deny all inbound.
	"locked": {},
}

// Preset returns the inbound rule set for a named preset.
func Preset(name string) ([]hcloud.FirewallRule, error) {
	rules, ok := presets[name]
	if !ok {
		return nil, fmt.Errorf("unknown preset %q: choose one of %v", name, PresetNames())
	}
	return rules, nil
}

// PresetNames returns the available preset names, sorted.
func PresetNames() []string {
	names := make([]string, 0, len(presets))
	for n := range presets {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// inTCP builds an inbound TCP rule for the given port, open to any source
// (IPv4 + IPv6).
func inTCP(port, desc string) hcloud.FirewallRule {
	return hcloud.FirewallRule{
		Direction:   hcloud.FirewallRuleDirectionIn,
		Protocol:    hcloud.FirewallRuleProtocolTCP,
		Port:        hcloud.Ptr(port),
		SourceIPs:   anyIPs(),
		Description: hcloud.Ptr(desc),
	}
}

// anyIPs returns the "from anywhere" source set (0.0.0.0/0 + ::/0).
func anyIPs() []net.IPNet {
	return []net.IPNet{mustCIDR("0.0.0.0/0"), mustCIDR("::/0")}
}

// mustCIDR parses a CIDR string into a net.IPNet, panicking on malformed input
// (only ever called with compile-time constants).
func mustCIDR(s string) net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic("firewall: bad CIDR " + s + ": " + err.Error())
	}
	return *n
}

// Package campaign orchestrates whole engagement stacks on Hetzner Cloud:
// deploy N identically-configured servers under one campaign label in a single
// call, then tear the whole set down again by that label. It can be imported
// independently of the CLI.
package campaign

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/franckferman/hetzner-cloud-manager/pkg/server"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// LabelKey is the label stamped on every server of a campaign (value = prefix),
// so the set can be selected/destroyed later.
const LabelKey = "campaign"

// maxConcurrent bounds how many provision/delete calls run at once.
const maxConcurrent = 5

// Service exposes campaign-level operations against the Hetzner Cloud API.
type Service struct {
	client *hcloud.Client
	srv    *server.Service
}

// New returns a new campaign Service.
func New(client *hcloud.Client) *Service {
	return &Service{client: client, srv: server.New(client)}
}

// Spec describes a campaign: a set of servers sharing one configuration.
type Spec struct {
	Prefix     string            // name prefix; servers are <Prefix>-<n>
	Count      int               // number of servers (min 1)
	ServerType string            // e.g. "cx22"
	Image      string            // e.g. "debian-12"
	Location   string            // optional, e.g. "nbg1"
	SSHKeys    []string          // names or IDs
	Firewalls  []string          // names or IDs
	Networks   []string          // private network names/IDs
	UserData   string            // cloud-init
	Labels     map[string]string // extra labels (campaign label added on top)
	Wait       bool              // poll until each server is running
}

// Deploy provisions Count servers named <Prefix>-<n>, all sharing the spec and
// tagged with the campaign label. Servers come up concurrently (bounded); on
// spec.Wait each is polled until running. It returns every server that was
// created (even on partial failure) alongside the aggregated error.
func (s *Service) Deploy(ctx context.Context, spec Spec) ([]*hcloud.Server, error) {
	if spec.Prefix == "" {
		return nil, errors.New("campaign: prefix required")
	}
	if spec.Count < 1 {
		spec.Count = 1
	}

	labels := map[string]string{LabelKey: spec.Prefix}
	for k, v := range spec.Labels {
		labels[k] = v
	}

	created := make([]*hcloud.Server, spec.Count)
	errs := batch(spec.Count, func(i int) error {
		name := fmt.Sprintf("%s-%d", spec.Prefix, i+1)
		srv, _, err := s.srv.Create(ctx, server.CreateOptions{
			Name:       name,
			ServerType: spec.ServerType,
			Image:      spec.Image,
			Location:   spec.Location,
			SSHKeys:    spec.SSHKeys,
			UserData:   spec.UserData,
			Labels:     labels,
			Networks:   spec.Networks,
			Firewalls:  spec.Firewalls,
			Start:      true,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		created[i] = srv
		if spec.Wait {
			ready, err := s.waitRunning(ctx, srv.ID)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			created[i] = ready
		}
		return nil
	})

	out := make([]*hcloud.Server, 0, spec.Count)
	for _, srv := range created {
		if srv != nil {
			out = append(out, srv)
		}
	}
	return out, errors.Join(errs...)
}

// Destroy deletes every server carrying the given label selector (k=v) and
// returns how many were deleted.
func (s *Service) Destroy(ctx context.Context, label string) (int, error) {
	srvs, err := s.client.Server.AllWithOpts(ctx, hcloud.ServerListOpts{
		ListOpts: hcloud.ListOpts{LabelSelector: label},
	})
	if err != nil {
		return 0, err
	}
	errs := batch(len(srvs), func(i int) error {
		if _, _, err := s.client.Server.DeleteWithResult(ctx, srvs[i]); err != nil {
			return fmt.Errorf("%s: %w", srvs[i].Name, err)
		}
		return nil
	})
	count := 0
	for _, e := range errs {
		if e == nil {
			count++
		}
	}
	return count, errors.Join(errs...)
}

// waitRunning polls a server by ID until it reports status running, returning
// the refreshed server (with public IPs populated).
func (s *Service) waitRunning(ctx context.Context, id int64) (*hcloud.Server, error) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		srv, _, err := s.client.Server.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if srv != nil && srv.Status == hcloud.ServerStatusRunning {
			return srv, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

// batch runs fn for indices 0..n-1 with bounded concurrency, returning a
// per-index error slice (errs[i] is the error from fn(i), or nil).
func batch(n int, fn func(i int) error) []error {
	errs := make([]error, n)
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			errs[i] = fn(i)
		}(i)
	}
	wg.Wait()
	return errs
}

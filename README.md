<div align="center">

# hetzner-cloud-manager

**A modular Go CLI and library for managing Hetzner Cloud infrastructure (VPS only).**

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE)
[![Hetzner Cloud API](https://img.shields.io/badge/API-Hetzner_Cloud-D50C2D?style=flat-square&logo=hetzner)](https://docs.hetzner.cloud/)
[![hcloud-go](https://img.shields.io/badge/built_on-hcloud--go_v2-D50C2D?style=flat-square)](https://github.com/hetznercloud/hcloud-go)

</div>

---

## Table of Contents

- [Overview](#overview)
- [Why hetzner-cloud-manager?](#why-hetzner-cloud-manager)
- [Features](#features)
- [Project Structure](#project-structure)
- [Installation](#installation)
- [Configuration](#configuration)
- [CLI Usage](#cli-usage)
  - [Servers](#servers)
  - [SSH Keys](#ssh-keys)
  - [Firewalls](#firewalls)
  - [Networks](#networks)
  - [Floating IPs](#floating-ips)
  - [Volumes](#volumes)
  - [Snapshots](#snapshots)
  - [Catalog: Server Types / Images / Locations](#catalog-server-types--images--locations)
  - [Campaign](#campaign)
  - [Rotate IPs](#rotate-ips)
  - [Audit](#audit)
  - [JSON Output](#json-output)
- [Library Usage](#library-usage)
- [Authorized Use](#authorized-use)
- [License](#license)

---

## Overview

`hetzner-cloud-manager` is built directly on [`hcloud-go`](https://github.com/hetznercloud/hcloud-go), the official Hetzner Cloud Go client. Two interfaces, one codebase:

- A **CLI tool** for operational use from the terminal - provision servers, wire up firewalls, rotate floating IPs, rebuild a burned node, snapshot and redeploy.
- A **Go library** (`pkg/`) whose packages can be imported directly into any Go program.

Unlike the official `hcloud` CLI, `hetzner-cloud-manager` calls the API directly via `hcloud-go` - no subprocess, no string parsing, proper Go types throughout.

Scope is deliberately narrow: **Hetzner Cloud servers (VPS)** and the resources around them. Dedicated / bare-metal (Robot) is out of scope. The primitive operations (create/list/delete/power) are all there, but the value is in the higher-level abstractions oriented at **Red Team infrastructure**: firewall presets, floating-IP rotation, one-shot `campaign` deploy/destroy, in-place `rebuild`, and a security `audit`.

---

## Why hetzner-cloud-manager?

| | hcloud CLI | bash + curl | Terraform / OpenTofu | hetzner-cloud-manager |
|---|---|---|---|---|
| **Type** | Official CLI | Ad-hoc scripts | Infrastructure-as-Code | CLI + Go library |
| **Firewall presets** | No | No | No | **Yes** (`ssh-only`, `web`, `c2-https`, `locked`) |
| **Floating-IP rotation** | Manual | Script it yourself | No | **Yes** (`floating-ip assign`, `campaign rotate-ips`) |
| **In-place rebuild (keep IPs)** | Yes (verbose) | Fragile | Destroy/replace | **Yes** (`server rebuild`) |
| **Campaign orchestration** | No | Manual | Partial | **Yes** (deploy / status / destroy / rotate) |
| **Security audit** | No | No | No | **Yes** (exit 1 on CRITICAL/HIGH) |
| **Importable as Go lib** | No | No | No | **Yes** (`import "pkg/server"`) |
| **Requires state file** | No | No | Yes (`.tfstate`) | No (stateless) |
| **Requires external binary** | Yes (`hcloud`) | `curl`, `jq` | Yes (`terraform`) | **No** |

**hcloud CLI** is fine for manual one-off ops. It covers every Hetzner Cloud resource but has no preset concept and no Red Team abstractions.

**bash + curl** is where most people start. It breaks down under engagement pressure: ID extraction with fragile `grep`/`jq`, no typed errors, scripts that diverge between operators.

**Terraform / OpenTofu** is the right tool for long-lived infrastructure. It is overkill for engagements: statefile management is a liability during ops and the feedback loop is slow.

**hetzner-cloud-manager** is the choice when you need to stand up a stack fast, swap a floating IP when it gets burned, rebuild a single node without disrupting the rest, tear everything down cleanly, and optionally embed all of that into a Go automation tool.

---

## Features

| Area | Command | Operations |
|---|---|---|
| **Servers** | `server` (`srv`, `s`) | list, get, create, delete, poweron, poweroff, reboot, reset, rebuild |
| **SSH Keys** | `ssh-key` (`sshkey`, `key`) | list, get, add (inline or file), delete |
| **Firewalls** | `firewall` (`fw`) | list, get, create (from preset), apply, detach, `preset list` |
| **Networks** | `network` (`net`) | list, get, create, delete, add-subnet |
| **Floating IPs** | `floating-ip` (`fip`) | list, get, create, delete, assign, unassign |
| **Volumes** | `volume` (`vol`) | list, get, create, delete, attach, detach |
| **Snapshots** | `snapshot` (`snap`) | list, get, create (from a server), delete |
| **Server Types** | `server-type` (`type`) | list (cores / memory / disk / arch / price) |
| **Images** | `image` (`img`) | list system images (OS) |
| **Locations** | `location` (`loc`, `region`) | list (city / country / network-zone) |
| **Campaign** | `campaign` | deploy, status, destroy, rotate-ips |
| **Audit** | `audit` | security scan with CRITICAL/HIGH/MEDIUM/INFO findings, CI-friendly exit codes |

Cross-cutting:

- `-o json` on every command for scripting and pipelines
- `--token` / `HCLOUD_TOKEN` for authentication
- Resource lookups accept **numeric IDs or names** interchangeably
- Firewall presets emit **inbound** rules only - Hetzner firewalls are stateful and default-allow outbound
- `Version` embedded at build time via `-ldflags` (see [`cmd/version.go`](cmd/version.go))

---

## Project Structure

```
hetzner-cloud-manager/
├── main.go                   # entrypoint -> cmd.Execute()
├── go.mod
├── Makefile
├── .env.example
├── LICENSE
├── README.md
│
├── cmd/                      # CLI commands (cobra) - not imported externally
│   ├── root.go               # root command + global --token / -o flags
│   ├── output.go             # table / json rendering helpers
│   ├── version.go            # version command
│   ├── server.go             # server list/get/create/delete/power/rebuild
│   ├── sshkey.go
│   ├── firewall.go           # firewall + presets
│   ├── network.go
│   ├── floatingip.go
│   ├── volume.go
│   ├── snapshot.go
│   ├── servertype.go
│   ├── image.go
│   └── location.go
│
└── pkg/                      # importable library packages (stable API surface)
    ├── client/               # authenticated *hcloud.Client factory
    ├── server/               # Server CRUD + power + rebuild
    ├── sshkey/
    ├── firewall/             # Firewalls + rule presets
    ├── network/              # private networks + subnets
    ├── floatingip/           # floating IPs (IP rotation primitive)
    ├── volume/               # block storage
    ├── snapshot/             # snapshots (images of type "snapshot")
    ├── servertype/           # VPS plan catalog
    ├── image/                # OS image catalog
    └── location/             # location / region catalog
```

`pkg/` is the stable, importable API surface. `cmd/` is CLI-only and not meant to be imported.

---

## Installation

**Prerequisites:** Go 1.23+

### go install

```bash
go install github.com/franckferman/hetzner-cloud-manager@latest
```

This installs a binary named `hetzner-cloud-manager` into your `GOBIN`.

### From source

```bash
git clone https://github.com/franckferman/hetzner-cloud-manager.git
cd hetzner-cloud-manager
make build          # -> ./hcm
./hcm version
# or install into $GOBIN as `hcm`:
make install
```

> **Shorthand:** the binary name is long. The examples below use `hcm`. Create the alias with
> `alias hcm=hetzner-cloud-manager`, or use `make install` which installs the binary as `hcm`.

---

## Configuration

Authentication uses a single Hetzner Cloud API token. Resolution order (first match wins):

| Method | Example |
|---|---|
| `--token` flag | `hcm --token <token> server list` |
| `HCLOUD_TOKEN` env var | `export HCLOUD_TOKEN=<token>` |

Copy `.env.example` and fill it in:

```bash
cp .env.example .env
export HCLOUD_TOKEN=$(grep -v '^#' .env | cut -d= -f2-)
```

Create a token in the Hetzner Cloud Console: **Project -> Security -> API Tokens** (Read & Write).

---

## CLI Usage

```
hcm [command] [subcommand] [flags]
```

Global flags, available on every command:

```
--token string      Hetzner Cloud API token (default: $HCLOUD_TOKEN)
-o, --output string   Output format: table (default) | json
```

> Examples assume `alias hcm=hetzner-cloud-manager`.

---

### Servers

Cloud servers (VPS). Every subcommand that targets a server accepts either its numeric ID or its name.

```bash
# List / inspect
hcm server list
hcm server get web-01

# Create (defaults: --type cx22, --image debian-12)
hcm server create web-01 --type cx22 --location nbg1 --ssh-key homelab

# Create with cloud-init, private network and firewall attached
hcm server create c2-node \
  --type cpx21 --image debian-12 --location fsn1 \
  --network c2-net \
  --firewall c2-fw \
  --user-data-file ./setup.sh

# IPv6-only server (no public IPv4)
hcm server create beacon-01 --type cx22 --no-ipv4

# Delete
hcm server delete web-01
hcm server rm 12345678

# Power management
hcm server poweron  web-01
hcm server poweroff web-01
hcm server reboot   web-01     # soft reboot
hcm server reset    web-01     # hard reset

# Rebuild - reinstall from an image, keeping the server ID and its IPs
hcm server rebuild c2-node --image debian-12
```

**`server create` flags:**

| Flag | Default | Description |
|---|---|---|
| `--type` | `cx22` | Server type (e.g. `cx22`, `cpx11`, `cpx21`) |
| `--image` | `debian-12` | Image name or ID |
| `--location` | (Hetzner default) | Location slug (e.g. `nbg1`, `fsn1`, `hel1`) |
| `--ssh-key` | none | SSH key name or ID (repeatable) |
| `--user-data` | none | cloud-init user data (inline) |
| `--user-data-file` | none | cloud-init user data from file |
| `--network` | none | Attach to a private network (repeatable) |
| `--firewall` | none | Apply a firewall (repeatable) |
| `--no-ipv4` | `false` | Provision without a public IPv4 (IPv6-only) |
| `--start` | `true` | Start the server after creation |

> When no SSH key is supplied, Hetzner generates a root password. `server create` prints it once (and includes it under `root_password` with `-o json`).

---

### SSH Keys

```bash
hcm ssh-key list
hcm ssh-key get homelab
hcm ssh-key add homelab --public-key-file ~/.ssh/id_ed25519.pub
hcm ssh-key add ci      --public-key "ssh-ed25519 AAAA..."
hcm ssh-key delete homelab
```

---

### Firewalls

Hetzner firewalls are **stateful** and **default-allow outbound**, so this tool only ever emits **inbound** rules. An empty rule set therefore means "drop all inbound" (default deny).

```bash
hcm firewall list
hcm firewall get c2-fw

# Create from a preset (or with no preset for a default-deny firewall)
hcm firewall create c2-fw --preset c2-https
hcm firewall create locked-fw            # no rules -> default-deny inbound

# Attach / detach a firewall to/from a server
hcm firewall apply  c2-fw c2-node
hcm firewall detach c2-fw c2-node

hcm firewall delete c2-fw
```

#### Presets

```bash
hcm firewall preset list
```

| Preset | Inbound rules | Use case |
|---|---|---|
| `ssh-only` | tcp/22 from any | Bastion / jump host |
| `web` | tcp/22, tcp/80, tcp/443 from any | Web-facing box |
| `c2-https` | tcp/443 from any | C2 beacon / redirector (no SSH exposed) |
| `locked` | none (default-deny inbound) | Fully locked node |

---

### Networks

Private networks let servers in the same network talk over an internal IP range that never leaves the Hetzner fabric - the channel for keeping a C2 node off the public internet behind a redirector.

```bash
hcm network list
hcm network get c2-net

# Create a private network (default range 10.0.0.0/16)
hcm network create c2-net --ip-range 10.20.0.0/16

# Add a cloud subnet in a network zone
hcm network add-subnet c2-net --range 10.20.1.0/24 --zone eu-central

hcm network delete c2-net

# Attach a server to a network at creation time
hcm server create c2-node --network c2-net ...
```

```
           Internet
               |
   Agent HTTPS :443
               |
        [Redirector]   public: 80/443 open (preset web)
         nginx proxy_pass http://10.20.1.2
               |
  private network 10.20.0.0/16   (stays inside the Hetzner fabric)
               |
        [C2 Server]   10.20.1.2   no public C2 port (preset locked)
```

---

### Floating IPs

Floating IPs can be reassigned between servers on the fly - the primitive behind fast source-IP rotation. Point DNS at the floating IP and swap the underlying server freely.

```bash
hcm floating-ip list
hcm floating-ip get 12345

# Create (type ipv4|ipv6, pinned to a home location)
hcm floating-ip create --type ipv4 --location nbg1 --description "redir-egress"

# Reassign on the fly (the rotation hot path)
hcm floating-ip assign 12345 redir-01
hcm floating-ip unassign 12345

hcm floating-ip delete 12345
```

---

### Volumes

Block-storage volumes, attachable to any server in the same location.

```bash
hcm volume list
hcm volume get loot-vol

hcm volume create loot-vol --size 50 --location nbg1
hcm volume attach loot-vol c2-node
hcm volume detach loot-vol

hcm volume delete loot-vol
```

---

### Snapshots

Snapshots are the foundation for repeatable deployments: provision one server, install and configure your tooling, snapshot it, then redeploy that exact state onto fresh servers with `server rebuild --image <snapshot-id>` (or a campaign). No reinstalling, no drift between nodes.

```bash
hcm snapshot list
hcm snapshot get 987654

# Freeze a configured server into a reusable image
hcm snapshot create c2-node --description "havoc-teamserver-v2"

hcm snapshot delete 987654
```

---

### Catalog: Server Types / Images / Locations

Read-only catalogs to look up what you can deploy.

```bash
# VPS plans (cores / memory / disk / arch / monthly price)
hcm server-type list

# System images (OS)
hcm image list

# Locations / regions (city / country / network zone)
hcm location list
```

---

### Campaign

`campaign` orchestrates the primitives above into a one-shot lifecycle: deploy a full stack, check status, rotate burned IPs, and tear everything down cleanly. It composes servers, firewall presets, private networks, snapshots and floating IPs - so anything a campaign does can also be done step-by-step with the commands above.

```bash
# Deploy a single-role stack
hcm campaign deploy \
  --name phish-q2 \
  --count 3 \
  --location fsn1 \
  --type cpx21 \
  --snapshot gophish-v2 \
  --preset web \
  --floating-ips \
  --user-data-file ./setup_gophish.sh

hcm campaign status  --name phish-q2
hcm campaign destroy --name phish-q2 --force
```

Multi-role stacks (C2 + redirectors) can be described with repeated `--role` specs, each with its own snapshot and firewall preset:

```bash
hcm campaign deploy \
  --name op-ghost \
  --location nbg1 \
  --role "c2:count=1:snapshot=c2-snap:preset=c2-https" \
  --role "redirector:count=3:snapshot=redir-snap:preset=web:floating-ips"
```

All resources for a campaign are tagged/labelled with the campaign name so `campaign destroy` can remove them in one shot.

---

### Rotate IPs

When a floating IP gets burned (blacklisted, domain seized), rotate the campaign's floating IPs onto fresh addresses without rebuilding the servers behind them:

```bash
hcm campaign rotate-ips --name op-ghost
#  op-ghost-redirector-01  1.2.3.4 -> 5.6.7.8
#  op-ghost-redirector-02  1.2.3.5 -> 5.6.7.9
```

To re-image a single burned node while the rest of the campaign stays live (the floating IP stays assigned):

```bash
hcm server rebuild op-ghost-c2-01 --image c2-snap
```

---

### Audit

Scan the project for security misconfigurations. Exits with code `1` on CRITICAL or HIGH findings, so it drops straight into CI.

```bash
hcm audit
hcm audit -o json | jq '.findings[] | select(.severity=="CRITICAL")'
```

| Severity | Check |
|---|---|
| CRITICAL | Server with no firewall attached |
| HIGH | Firewall rule exposes SSH (tcp/22) to `0.0.0.0/0` |
| MEDIUM | Floating IP not assigned to any server (idle billing) |
| INFO | Snapshot older than the configured age threshold |

---

### JSON Output

Pass `-o json` to any command for machine-readable output:

```bash
hcm server list -o json | jq '.[].id'
hcm server-type list -o json | jq -r '.[] | "\(.name)\t\(.cores)c/\(.memory)GB"'
hcm floating-ip list -o json | jq '.[] | select(.server == null)'
```

---

## Library Usage

Every `pkg/` package is stateless: build one `*hcloud.Client`, wrap it in a service, and every method takes a `context.Context`. Resource getters accept numeric IDs or names.

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/franckferman/hetzner-cloud-manager/pkg/client"
	"github.com/franckferman/hetzner-cloud-manager/pkg/firewall"
	"github.com/franckferman/hetzner-cloud-manager/pkg/floatingip"
	"github.com/franckferman/hetzner-cloud-manager/pkg/network"
	"github.com/franckferman/hetzner-cloud-manager/pkg/server"
	"github.com/franckferman/hetzner-cloud-manager/pkg/snapshot"
)

func main() {
	// Authenticated client (falls back to $HCLOUD_TOKEN when arg is empty).
	c, err := client.New(os.Getenv("HCLOUD_TOKEN"))
	if err != nil {
		panic(err)
	}
	ctx := context.Background()

	// Private network
	netSvc := network.New(c)
	nw, _ := netSvc.Create(ctx, "c2-net", "10.20.0.0/16", nil)

	// Firewall from a preset
	fwSvc := firewall.New(c)
	rules, _ := firewall.Preset("c2-https")     // inbound tcp/443 from any
	fw, _ := fwSvc.Create(ctx, "c2-fw", rules, nil)

	// Server: create returns the server and the generated root password
	// (empty when SSH keys were supplied).
	srvSvc := server.New(c)
	srv, rootPw, _ := srvSvc.Create(ctx, server.CreateOptions{
		Name:       "c2-node",
		ServerType: "cpx21",
		Image:      "debian-12",
		Location:   "nbg1",
		Networks:   []string{nw.Name},
		Firewalls:  []string{fw.Name},
		UserData:   "#cloud-config\nruncmd:\n  - apt-get update -y\n",
		Start:      true,
	})
	fmt.Println("server", srv.ID, "root pw:", rootPw)

	// Rebuild a burned node in place (keeps IPs)
	_ = srvSvc.Rebuild(ctx, srv.Name, "debian-12")

	// Floating IP + rotation
	fipSvc := floatingip.New(c)
	fip, _ := fipSvc.Create(ctx, "ipv4", "nbg1", "redir-egress")
	_ = fipSvc.Assign(ctx, fmt.Sprint(fip.ID), srv.Name)
	_ = fipSvc.Unassign(ctx, fmt.Sprint(fip.ID))

	// Snapshot the configured node for repeatable redeploys
	snapSvc := snapshot.New(c)
	img, _ := snapSvc.Create(ctx, srv.Name, "c2-golden")
	fmt.Println("snapshot", img.ID)
}
```

Available services (all constructed with `New(*hcloud.Client)`):

| Package | Constructor | Highlights |
|---|---|---|
| `pkg/client` | `client.New(token string)` | `*hcloud.Client` factory; reads `HCLOUD_TOKEN` |
| `pkg/server` | `server.New(c)` | `List` / `Get` / `Create(CreateOptions)` / `Delete` / `PowerOn`/`PowerOff`/`Reboot`/`Reset` / `Rebuild` |
| `pkg/sshkey` | `sshkey.New(c)` | `List` / `Get` / `Add` / `Delete` |
| `pkg/firewall` | `firewall.New(c)` | `Create` / `Apply` / `Detach`; `firewall.Preset(name)`, `firewall.PresetNames()` |
| `pkg/network` | `network.New(c)` | `Create` / `AddSubnet` / `Members` |
| `pkg/floatingip` | `floatingip.New(c)` | `Create` / `Assign` / `Unassign` |
| `pkg/volume` | `volume.New(c)` | `Create` / `Attach` / `Detach` |
| `pkg/snapshot` | `snapshot.New(c)` | `List` / `Create(server, desc)` / `Delete` |
| `pkg/servertype` | `servertype.New(c)` | `List` (VPS plans) |
| `pkg/image` | `image.New(c)` | `List` (OS images) |
| `pkg/location` | `location.New(c)` | `List` (locations) |

---

## Authorized Use

This tool is intended for **authorized security engagements only** - red-team operations, penetration tests, and infrastructure you own or are explicitly contracted to assess. The Red Team abstractions (firewall presets, floating-IP rotation, campaign orchestration) exist to make legitimate, scoped assessments faster and cleaner.

Deploying attack infrastructure against systems without a signed authorization / rules-of-engagement is illegal. You are solely responsible for how you use it and for staying within the bounds of your engagement, applicable law, and Hetzner's [Terms of Service](https://www.hetzner.com/legal/legal-notice) and acceptable-use policy.

---

## License

This project is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Franck Ferman.

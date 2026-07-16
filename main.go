// hetzner-cloud-manager: a red-team-oriented CLI + Go library for the Hetzner
// Cloud API (VPS / cloud servers only). Ports the do-manager design to hcloud-go.
package main

import "github.com/franckferman/hetzner-cloud-manager/cmd"

func main() {
	cmd.Execute()
}

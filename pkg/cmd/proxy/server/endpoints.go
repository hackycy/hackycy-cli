package server

import (
	"errors"
	"net/netip"
	"strings"
)

func (input *Input) validateEndpoints(agentEnabled bool) error {
	// Pin localhost to a literal so resolution cannot change the transport policy.
	if input.Address == "localhost" {
		input.Address = "127.0.0.1"
	}
	ip, err := netip.ParseAddr(input.Address)
	if err != nil || ip.Zone() != "" {
		return errors.New("--address must be an IP address or localhost")
	}
	input.Address = ip.Unmap().String()
	if agentEnabled {
		addr, err := netip.ParseAddrPort(input.AgentListen)
		if err != nil || addr.Addr().Zone() != "" {
			return errors.New("--agent-listen requires an IP address and port")
		}
	}
	scheme, host, ok := strings.Cut(input.CaddyAdmin, "://")
	if ok && scheme == "unix" && protectedSocket(host) {
		return nil
	}
	if ok && (scheme == "http" || scheme == "https") {
		addr, err := netip.ParseAddrPort(strings.TrimSuffix(host, "/"))
		if err == nil && addr.Addr().Zone() == "" && addr.Addr().IsLoopback() && addr.Port() != 0 {
			return nil
		}
	}
	return errors.New("--caddy-admin requires a loopback URL or a private Unix socket")
}

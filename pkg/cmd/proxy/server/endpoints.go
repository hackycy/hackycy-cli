package server

import (
	"errors"
	"net/netip"
	"strings"
)

func (input *Input) parseEndpoints(address string, port uint16, agent string, agentEnabled bool) error {
	// Pin localhost to a literal so resolution cannot change the transport policy.
	if address == "localhost" {
		address = "127.0.0.1"
	}
	ip, err := netip.ParseAddr(address)
	if err != nil || ip.Zone() != "" {
		return errors.New("--address must be an IP address or localhost")
	}
	input.Management = netip.AddrPortFrom(ip.Unmap(), port)
	if agentEnabled {
		addr, err := netip.ParseAddrPort(agent)
		if err != nil || addr.Addr().Zone() != "" {
			return errors.New("--agent-listen requires an IP address and port")
		}
		input.AgentListen = addr
	}
	scheme, host, ok := strings.Cut(input.CaddyAdmin, "://")
	if ok && scheme == "unix" && !strings.ContainsAny(host, "?#") && protectedSocket(host) {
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

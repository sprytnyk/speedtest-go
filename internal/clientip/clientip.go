package clientip

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

type Resolver struct {
	proxies []netip.Prefix
	header  string
}

func New(proxies []string, header string) (Resolver, error) {
	r := Resolver{header: http.CanonicalHeaderKey(strings.TrimSpace(header))}
	switch r.header {
	case "X-Forwarded-For", "X-Real-Ip", "Client-Ip", "Cf-Connecting-Ipv6":
	default:
		return Resolver{}, fmt.Errorf("invalid trusted_proxy_header %q", header)
	}

	for _, entry := range proxies {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(entry)
		if err != nil {
			addr, err := netip.ParseAddr(entry)
			if err != nil || addr.Zone() != "" {
				return Resolver{}, fmt.Errorf("invalid trusted_proxies entry %q", entry)
			}
			prefix = netip.PrefixFrom(addr, addr.BitLen())
		}
		if prefix.Addr().Is4In6() {
			if prefix.Bits() < 96 {
				return Resolver{}, fmt.Errorf("invalid IPv4-mapped prefix %q", entry)
			}
			prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
		}
		r.proxies = append(r.proxies, prefix.Masked())
	}
	return r, nil
}

func (r Resolver) trusted(addr netip.Addr) bool {
	for _, prefix := range r.proxies {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func (r Resolver) Resolve(req *http.Request) string {
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		host = req.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return ""
	}
	peer = peer.WithZone("").Unmap()
	if !r.trusted(peer) {
		return peer.String()
	}

	values := req.Header.Values(r.header)
	if r.header != "X-Forwarded-For" {
		if len(values) == 1 {
			addr, err := netip.ParseAddr(strings.TrimSpace(values[0]))
			if err == nil && addr.Zone() == "" && (r.header != "Cf-Connecting-Ipv6" || addr.Unmap().Is6()) {
				return addr.Unmap().String()
			}
		}
		return peer.String()
	}

	for i := len(values) - 1; i >= 0; i-- {
		chain := strings.Split(values[i], ",")
		for j := len(chain) - 1; j >= 0; j-- {
			addr, err := netip.ParseAddr(strings.TrimSpace(chain[j]))
			if err != nil || addr.Zone() != "" {
				return peer.String()
			}
			if !r.trusted(addr.Unmap()) {
				return addr.Unmap().String()
			}
		}
	}
	return peer.String()
}

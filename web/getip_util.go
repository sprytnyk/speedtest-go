package web

import "net/netip"

// specialRanges lists private and special-purpose ranges, mirroring the PHP
// getLocalOrPrivateIpInfo() function. Addresses in these ranges are never sent
// to the ISP lookup API.
var specialRanges = []struct {
	prefix netip.Prefix
	desc   string
}{
	{netip.MustParsePrefix("::1/128"), "localhost IPv6 access"},
	{netip.MustParsePrefix("fe80::/10"), "link-local IPv6 access"},
	{netip.MustParsePrefix("fc00::/7"), "ULA IPv6 access"},
	{netip.MustParsePrefix("127.0.0.0/8"), "localhost IPv4 access"},
	{netip.MustParsePrefix("10.0.0.0/8"), "private IPv4 access"},
	{netip.MustParsePrefix("172.16.0.0/12"), "private IPv4 access"},
	{netip.MustParsePrefix("192.168.0.0/16"), "private IPv4 access"},
	{netip.MustParsePrefix("169.254.0.0/16"), "link-local IPv4 access"},
	{netip.MustParsePrefix("100.64.0.0/10"), "CGNAT IPv4 access"},
}

// classifyPrivateIP returns a human-readable description if the IP is a
// private or special-purpose address, or an empty string otherwise.
func classifyPrivateIP(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ""
	}
	// Prefix.Contains never matches zoned or IPv4-mapped addresses
	addr = addr.WithZone("").Unmap()
	for _, r := range specialRanges {
		if r.prefix.Contains(addr) {
			return r.desc
		}
	}
	return ""
}

package norm

import (
	"net/netip"
)

// IP normalizes an IP address to its canonical form (lowercase, compressed
// IPv6) and reports whether the result is valid.
func IP(s string) (string, bool) {
	s = scrub(s)
	if a, err := netip.ParseAddr(s); err == nil && a.Zone() == "" {
		return a.String(), true
	}
	return s, false
}

// IPv4 normalizes an IPv4 address and reports whether the result is valid.
func IPv4(s string) (string, bool) {
	s = scrub(s)
	if a, err := netip.ParseAddr(s); err == nil && a.Is4() {
		v := a.String()
		return v, true
	}
	return s, false
}

// IPv6 normalizes an IPv6 address to its canonical, compressed lowercase form
// and reports whether the result is valid.
func IPv6(s string) (string, bool) {
	s = scrub(s)
	if a, err := netip.ParseAddr(s); err == nil && a.Is6() && a.Zone() == "" {
		v := a.String()
		return v, true
	}
	return s, false
}

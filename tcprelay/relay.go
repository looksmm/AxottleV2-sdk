// Package tcprelay models one fixed TCP listener linked to one managed entry.
// The client address is separate from the bridge identity used by REALITY.
package tcprelay

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"time"
)

// An omitted backend keeps the wire format of the original socket-proxyd agent.
type Backend string

const (
	Systemd Backend = "systemd"
	Nginx   Backend = "nginx"
)

func (b Backend) Effective() Backend {
	if b == "" {
		return Systemd
	}
	return b
}
func (b Backend) Valid() bool { return b.Effective() == Systemd || b == Nginx }

type Config struct {
	Site       *Site   `json:"site,omitempty"`
	Backend    Backend `json:"backend,omitempty"`
	ListenIP   string  `json:"listen_ip"`
	Port       int     `json:"port"`
	TargetPort int     `json:"target_port,omitempty"`
	TargetIP   string  `json:"target_ip"`
	ServerName string  `json:"server_name"`
	Limit      int     `json:"limit"`
}

var domain = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`)

// ValidDomain reports whether s matches a normalized public hostname syntax.
func ValidDomain(s string) bool { return domain.MatchString(s) }

// First version: bind the single inventory IPv4 address, never wildcard/dual
// stack. The downstream bridge controls its own egress (including IPv6).
func Public(ip string) bool {
	a, err := netip.ParseAddr(ip)
	if err != nil || !a.Is4() || !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	for _, prefix := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4"} {
		if netip.MustParsePrefix(prefix).Contains(a) {
			return false
		}
	}
	return true
}

// Keep Public IPv4-only for callers that require an IPv4 socket. A relay
// can also pin a single global IPv6 literal. Reject mapped and scoped IPs.
func RelayIP(ip string) bool {
	if Public(ip) {
		return true
	}
	a, err := netip.ParseAddr(ip)
	if err != nil || a.Zone() != "" || a.String() != ip || !netip.MustParsePrefix("2000::/3").Contains(a) {
		return false
	}
	for _, p := range []string{"2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20"} {
		if netip.MustParsePrefix(p).Contains(a) {
			return false
		}
	}
	return true
}

// Zero is the original, implicit HTTPS port on the wire.
func (c Config) BridgePort() int {
	if c.TargetPort == 0 {
		return 443
	}
	return c.TargetPort
}
func (c Config) Upstream() string { return net.JoinHostPort(c.TargetIP, strconv.Itoa(c.BridgePort())) }
func (c Config) Listener() string { return net.JoinHostPort(c.ListenIP, strconv.Itoa(c.Port)) }

func (c Config) Valid() bool {
	return c.SiteAllowed() && c.Backend.Valid() && RelayIP(c.ListenIP) && RelayIP(c.TargetIP) && (c.BridgePort() == 443 || c.BridgePort() >= 1024 && c.BridgePort() <= 65535) && c.TargetIP != c.ListenIP &&
		(c.Port == 443 || c.Port >= 1024 && c.Port <= 65535) && c.Limit >= 16 && c.Limit <= 4096 &&
		validName(c.ServerName)
}

// Probe the certificate through a specific listener, without DNS substitution,
// redirects, proxies, or sending user traffic. Xray checks run separately.
func (c Config) Probe(ctx context.Context, public bool) error {
	if !c.Valid() {
		return errors.New("Некорректные параметры TCP-ретранслятора")
	}
	endpoint := c.Upstream()
	if public {
		endpoint = c.Listener()
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	dialer := tls.Dialer{Config: &tls.Config{ServerName: c.ServerName, MinVersion: tls.VersionTLS12}}
	conn, err := dialer.DialContext(ctx, "tcp", endpoint)
	if err != nil {
		return errors.New("Не удалось подтвердить TLS на " + endpoint + " для " + c.ServerName)
	}
	return conn.Close()
}

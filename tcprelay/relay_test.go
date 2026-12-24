package tcprelay

import "testing"

func TestEndpointValidation(t *testing.T) {
	c := Config{ListenIP: "1.2.3.4", TargetIP: "5.6.7.8", Port: 443, Limit: 256, ServerName: "bridge.example.org"}
	if !c.Valid() {
		t.Fatal("valid fixture rejected")
	}
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "100.64.1.1", "0.0.0.0", "203.0.113.1", "5.6.7.8\n[Service]", "::ffff:5.6.7.8", "::1", "bridge.example.org", "1.2.3.4"} {
		x := c
		x.TargetIP = ip
		if x.Valid() {
			t.Errorf("accepted target %q", ip)
		}
	}
	for _, name := range []string{"", "localhost", "bridge.local", "a.internal", "bad\nname.org", "a.123", "a.example.org:443"} {
		x := c
		x.ServerName = name
		if x.Valid() {
			t.Errorf("accepted name %q", name)
		}
	}
	for _, port := range []int{-1, 0, 22, 80, 65536} {
		x := c
		x.Port = port
		if x.Valid() {
			t.Errorf("accepted port %d", port)
		}
	}
}

func TestRelaySiteValidation(t *testing.T) {
	s := Site{Domain: "site.example.org", Template: "inkdown", Unknown: "reject"}
	c := Config{Backend: Nginx, ListenIP: "1.2.3.4", TargetIP: "5.6.7.8", Port: 443, Limit: 256, ServerName: "bridge.example.org", Site: &s}
	if !c.Valid() {
		t.Fatal("valid page rejected")
	}
	for _, edit := range []func(*Config){
		func(q *Config) { q.Backend = Systemd },
		func(q *Config) { q.Port = 8443 },
		func(q *Config) { q.Site.Domain = q.ServerName },
		func(q *Config) { q.Site.Domain = "bad.example.org\n[Service]" },
		func(q *Config) { q.Site.Template = "../private" },
		func(q *Config) { q.Site.Unknown = "bridge" },
	} {
		other, v := c, s
		other.Site = &v
		edit(&other)
		if other.Valid() {
			t.Fatal(other)
		}
	}
}

func TestRelayPinnedEndpoint(t *testing.T) {
	c := Config{ListenIP: "1.2.3.4", TargetIP: "2606:4700:4700::1111", TargetPort: 9443, Port: 8443, ServerName: "bridge.example.org", Limit: 32}
	if !c.Valid() || c.Upstream() != "[2606:4700:4700::1111]:9443" || c.Listener() != "1.2.3.4:8443" || Public(c.TargetIP) {
		t.Fatal(c)
	}
	c.ListenIP, c.TargetIP = c.TargetIP, c.ListenIP
	c.TargetPort = 0
	if !c.Valid() || c.Listener() != "[2606:4700:4700::1111]:8443" || c.Upstream() != "1.2.3.4:443" {
		t.Fatal(c)
	}
	for _, v := range []int{-1, 22, 80, 65536} {
		c.TargetPort = v
		if c.Valid() {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"::", "::1", "fc00::1", "fe80::a", "::ffff:1.2.3.4", "2001:db8::1", "2002::1", "2606:4700::1%en0"} {
		if RelayIP(v) {
			t.Fatal(v)
		}
	}
}

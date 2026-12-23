package availability

import (
	"context"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRelayEndpoint(t *testing.T) {
	n := Node{Target: Target{"1.1.1.1", "edge.example.org"}, Relay: &RelayCheck{Port: 8443, SNI: "example.com", Generation: 1}}
	addr, endpoint := n.frontEndpoint()
	if !n.Valid() || n.PeerEligible() || n.Host != "edge.example.org" || addr != "1.1.1.1:8443" || endpoint.Host != "example.com" || endpoint.IP != n.IP {
		t.Fatal(n, addr, endpoint)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "example.com" || r.TLS.ServerName != "example.com" {
			t.Error("wrong HTTP or TLS name")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	c, err := net.Dial("tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if got := exchange(ctx, c, endpoint, nil, Sample{}, roots); got.Code != "ok" || got.HTTP != 204 {
		t.Fatal(got)
	}
	n.Host = ""
	if !n.Valid() {
		t.Fatal("relay without optional domain")
	}
	n.Relay.Port = 22
	if n.Valid() {
		t.Fatal("low port allowed")
	}
	n.Relay.Port = 443
	n.IP = "127.0.0.1"
	if n.Valid() {
		t.Fatal("loopback allowed")
	}
	n.IP = "1.1.1.1"
	n.Host = "edge.example.org"
	n.Relay = &RelayCheck{}
	if n.Valid() || n.PeerEligible() {
		t.Fatal("detached relay treated as a web server")
	}
	n.Relay = nil
	if addr, tgt := n.frontEndpoint(); !n.Valid() || !n.PeerEligible() || addr != "1.1.1.1:443" || tgt != n.Target {
		t.Fatal("normal node changed")
	}
}

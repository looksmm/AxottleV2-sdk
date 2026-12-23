package availability

import (
	"context"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/looksmm/AxottleV2-sdk/healthpolicy"
)

func TestStrictScope(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "0.0.0.0", "10.1.1.1", "192.0.2.3", "100.64.0.1", "::1", "fc00::1", "169.254.169.254", "::ffff:127.0.0.1", "2001:db8::1"} {
		if (Target{ip, "one.example.org"}).Valid() {
			t.Fatal(ip)
		}
	}
	for _, host := range []string{"user@localhost", "a.b:80", "host", "a..b", "127.0.0.1", "a.\r\nb.com", "h.t/"} {
		if (Target{"1.1.1.1", host}).Valid() {
			t.Fatal(host)
		}
	}
	if _, err := (Request{Targets: []Target{{"1.1.1.1", "one.example.org"}}}).Execute(t.Context()); err == nil {
		t.Fatal("expired task")
	}
}

func TestRealTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	for _, tc := range []struct{ name, code string }{{"example.com", "ok"}, {"wrong.invalid", "certificate"}} {
		c, e := net.Dial("tcp", server.Listener.Addr().String())
		if e != nil {
			t.Fatal(e)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		r := exchange(ctx, c, Target{Host: tc.name}, nil, Sample{}, roots)
		cancel()
		c.Close()
		if r.Code != tc.code || r.Sent == 0 || r.Read == 0 || !r.Hello {
			t.Fatalf("%+v", r)
		}
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	c, e := net.Dial("tcp", l.Addr().String())
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	s, e := l.Accept()
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	r := exchange(ctx, c, Target{Host: "example.org"}, func(o Observation) <-chan string {
		if o.Client != s.RemoteAddr().String() {
			t.Error("wrong tuple")
		}
		ch := make(chan string, 1)
		ch <- "received"
		return ch
	}, Sample{}, nil)
	if r.Code != "tls_timeout" || r.Read != 0 || r.Evidence != "received" {
		t.Fatal(r)
	}
}

func TestFirstReading(t *testing.T) {
	var state State
	r := Reading{At: 1, Total: 1}
	if !state.Add("core", r, healthpolicy.Default()) || state.Add("core", r, healthpolicy.Default()) || state.Sources["core"].Failed != 1 {
		t.Fatal("first reading must be counted exactly once")
	}
}

func TestIndependentSamples(t *testing.T) {
	p := healthpolicy.Default()
	p.Front = true
	p.Peers = true
	s := State{Sources: map[string]Reading{}}
	at := int64(10000)
	step := func(key string, advance int64, ok int) {
		at += advance
		s.Add(key, Reading{At: at, OK: ok, Total: 1}, p)
		s.summarize(at, p, map[string]string{"peer": "Other"})
	}
	for i := 0; i < 8; i++ {
		step("core", 0, 0)
	}
	if s.Signal.Status != "pending" || s.Sources["core"].Failed != 1 {
		t.Fatal("poll counting same sample")
	}
	step("core", 120, 0)
	step("core", 120, 0)
	if s.Signal.Status != "incident" {
		t.Fatal(s)
	}
	for range 3 {
		step("peer", 1, 1)
	}
	if s.Signal.Status != "incident" {
		t.Fatal("peer cleared incident")
	}
	step("core", 120, 1)
	step("core", 120, 1)
	if s.Signal.Status != "incident" {
		t.Fatal("early recovery")
	}
	step("core", 120, 1)
	if s.Signal.Status != "ok" {
		t.Fatal(s)
	}
	step("xray", 1, 0)
	step("xray", 300, 0)
	step("xray", 300, 0)
	if s.Signal.Status != "incident" {
		t.Fatal("tunnel incident missed")
	}
	s.summarize(at+1000, p, nil)
	if s.Signal.Status != "unknown" {
		t.Fatal("expired readings reported as recovery")
	}
}

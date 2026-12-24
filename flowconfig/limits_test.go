package flowconfig

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestClientTransferLimits(t *testing.T) {
	y := NewYandexOrigin("node", "origin.example.org", "edge.example.org")
	c, s := YandexClient(y.Path), y.Server()
	if c["uplinkChunkSize"] != 4096 || c["scMaxEachPostBytes"] != 4096 || s["uplinkChunkSize"] != 16384 || s["scMaxEachPostBytes"] != 32768 || c["uplinkDataKey"] != s["uplinkDataKey"] {
		t.Fatal(c, s)
	}
	req, _, e := CDNProbe(t.Context(), y.Address, y.Path, true)
	if e != nil || len(req.Header.Get("X-Axottle-Check")) != base64.RawURLEncoding.EncodedLen(4096) {
		t.Fatal(e)
	}
	var v map[string]any
	if err := json.Unmarshal(BalancerJSON(nil, true), &v); err != nil {
		t.Fatal(err)
	}
	p := v["pingConfig"].(map[string]any)
	if p["sampling"] != float64(2) || p["timeout"] != "3s" || p["interval"] != "60s" {
		t.Fatal(p)
	}
}

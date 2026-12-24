package flowconfig

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
)

// YandexOrigin is an installation receipt. Only the installer chooses the path
// and local socket. Client-controlled graph data cannot change the upstream.
type YandexOrigin struct {
	Origin  string `json:"origin"`
	Address string `json:"address"`
	Path    string `json:"path"`
}

const YandexPort = 9003

// Limit both an individual field and the raw data encoded into a single GET.
// Reducing only the field size still allows a request with many large fields.
const YandexChunkSize = 4096
const YandexUploadBytes = 4096

func NewYandexOrigin(id, origin, address string) YandexOrigin {
	sum := sha256.Sum256([]byte("axottle-cdn-v1/" + id + "/" + origin))
	return YandexOrigin{origin, address, fmt.Sprintf("/xhttp/%x", sum[:12])}
}
func (y YandexOrigin) Valid(id, origin string) bool {
	return id != "" && WebDomain(y.Origin) && WebDomain(y.Address) && y.Address != y.Origin &&
		strings.ToLower(y.Address) == y.Address && strings.ToLower(y.Origin) == y.Origin && y == NewYandexOrigin(id, origin, y.Address)
}

var cdnPath = regexp.MustCompile("^/xhttp/[a-f0-9]{24}$")

// Only these options are copied into Remnawave and the monitoring client.
// In particular an arbitrary secondary download destination is never accepted.
func YandexClient(path string) map[string]any {
	if !cdnPath.MatchString(path) {
		return nil
	}
	return map[string]any{
		"path": path, "noSSEHeader": true, "uplinkHTTPMethod": "GET", "uplinkDataPlacement": "header", "uplinkDataKey": "X-Data",
		"uplinkChunkSize": YandexChunkSize, "scMaxEachPostBytes": YandexUploadBytes, "scMinPostsIntervalMs": 10, "serverMaxHeaderBytes": 65536,
		"xPaddingBytes": "100-1000", "xPaddingKey": "_token", "xPaddingHeader": "X-Signature", "xPaddingMethod": "tokenish", "xPaddingPlacement": "query", "xPaddingObfsMode": true,
		"xmux": map[string]any{"cMaxReuseTimes": 64, "maxConnections": 4, "hKeepAlivePeriod": 30, "hMaxRequestTimes": "200-400", "hMaxReusableSecs": "900-1800"},
	}
}
func (y YandexOrigin) Server() map[string]any {
	x := YandexClient(y.Path)
	if x == nil {
		return nil
	}
	// The listener must continue to accept previously issued client profiles.
	x["uplinkChunkSize"], x["scMaxEachPostBytes"] = 16384, 32768
	x["host"], x["mode"], x["scMaxBufferedPosts"], x["scStreamUpServerSecs"] = "", "packet-up", 30, "20-80"
	return x
}

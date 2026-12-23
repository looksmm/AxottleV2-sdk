// Package flowconfig shares pure per-Flow delivery models, validators and wire contracts.
package flowconfig

import (
	"errors"
	"slices"
)

const (
	ConfiguratorModeInjectHosts       = "inject_hosts"
	ConfiguratorModeInjectHostsRelays = "inject_hosts_relays"
	ConfiguratorModeServerBalancer    = "server_balancer"
)

var validConfiguratorModes = []string{
	ConfiguratorModeInjectHosts,
	ConfiguratorModeInjectHostsRelays,
	ConfiguratorModeServerBalancer,
}

// ValidConfiguratorMode reports whether mode is a supported Flow configurator mode.
func ValidConfiguratorMode(mode string) bool {
	return slices.Contains(validConfiguratorModes, mode)
}

type ConfiguratorModeOption struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Recommended bool   `json:"recommended,omitempty"`
}

func ConfiguratorModeCatalog() []ConfiguratorModeOption {
	return []ConfiguratorModeOption{
		{
			ID:          ConfiguratorModeInjectHosts,
			Title:       "Прямые выходы и мосты",
			Description: "Клиент может подключаться напрямую или через входные ноды Flow. Приоритет определяют настройки балансировки.",
			Recommended: true,
		},
		{
			ID:          ConfiguratorModeInjectHostsRelays,
			Title:       "Только через входные ноды",
			Description: "Клиент выбирает доступный вход. Дальнейший путь задают связи и правила на схеме.",
		},
		{
			ID:          ConfiguratorModeServerBalancer,
			Title:       "Балансировка на сервере",
			Description: "Клиент подключается к входной ноде. Она выбирает выход по правилам Flow.",
		},
	}
}

// Empty Fingerprint preserves block-specific settings for existing flows.
type Settings struct {
	Relays      Relays `json:"tcp_relays,omitempty"`
	XHTTP       XHTTP  `json:"xhttp,omitzero"`
	Mode        string `json:"mode"`
	Fingerprint string `json:"fingerprint"`
	// The zero value enables the tested server policy for existing Flows and presets.
	DisableXHTTPPing bool `json:"disable_xhttp_ping"`
}

var fingerprints = []string{"chrome", "firefox", "safari", "ios", "edge", "android"}

// Fingerprints returns the allowed uTLS client fingerprints.
func Fingerprints() []string { return slices.Clone(fingerprints) }

// ValidFingerprint reports whether fp is an allowed uTLS client fingerprint.
func ValidFingerprint(fp string) bool { return slices.Contains(fingerprints, fp) }

var ErrInvalid = errors.New("Проверьте режим, fingerprint и диапазоны XHTTP. Выберите один лимит XMUX.")

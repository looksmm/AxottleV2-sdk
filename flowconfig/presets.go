package flowconfig

import (
	"encoding/json"
	"maps"
)

// Preset contains only delivery settings. Block IDs, squad assignments and
// connection credentials must never be copied between Flows.
type Preset struct {
	Settings
	Name     string          `json:"name"`
	Balancer json.RawMessage `json:"balancer_settings"`
}

type PresetRequest struct {
	Action string `json:"action"`
	Name   string `json:"name"`
}

// RecommendedPreset returns independent settings, including the JSON buffer.
func RecommendedPreset() Preset {
	return Preset{
		Settings: Settings{Mode: ConfiguratorModeInjectHosts, Fingerprint: "firefox"},
		Name:     "Прямые выходы с резервом через РФ",
		Balancer: json.RawMessage(`{
   "strategy":{"type":"leastPing"},
   "pingConfig":{"destination":"https://www.gstatic.com/generate_204","httpMethod":"HEAD","interval":"60s","timeout":"3s","sampling":2}
 }`),
	}
}

// BalancerJSON gives new Flows an explicit strategy, independent of pool defaults.
// Keep custom probes and any deliberately selected alternative strategy.
func BalancerJSON(settings map[string]any, creating bool) json.RawMessage {
	if creating && len(settings) == 0 {
		return RecommendedPreset().Balancer
	}
	strategy, _ := settings["strategy"].(map[string]any)
	kind, _ := strategy["type"].(string)
	if kind == "leastPing" || (creating && kind == "") {
		settings = maps.Clone(settings)
		settings["strategy"] = map[string]any{"type": "leastPing"}
	}
	raw, _ := json.Marshal(settings)
	return raw
}

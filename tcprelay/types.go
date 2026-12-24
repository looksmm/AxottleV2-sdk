package tcprelay

import "errors"

type Target struct {
	Port   int    `json:"port"`
	ID     string `json:"id"`
	Name   string `json:"name"`
	IP     string `json:"ip"`
	Domain string `json:"domain"`
	Conn   string `json:"connection_id"`
}

type Binding struct {
	Config
	ID     string `json:"id"`
	Name   string `json:"name"`
	Target string `json:"target_id"`
	Bridge string `json:"bridge"`
	// Keep the advertised name in the reviewed plan, separate from the
	// agent's listener and the bridge's REALITY identity.
	ClientAddress string `json:"client_address,omitempty"`
}

var ErrBinding = errors.New("TCP-ретранслятор недоступен или больше не связан с выбранным мостом. Проверьте ноду и пересоберите план")

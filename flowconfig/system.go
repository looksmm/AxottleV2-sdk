package flowconfig

import "strings"

// System is an access boundary. A matching remote name alone never grants
// Axottle ownership. Pin the UUID to a single connection and project.
const SystemSquad = "System"

func ReservedSquad(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	return name == "system" || name == "axottle-health" || strings.HasPrefix(name, "axottle-cu-") && strings.HasSuffix(name, "-transit")
}

type SystemMember struct {
	Flow     string
	Username string
	UserID   int64
	Inbounds []string
	Pending  []string
	Detached bool
}

type SystemRegistry struct {
	Project, Connection, Squad string
	Members                    map[string]SystemMember
}

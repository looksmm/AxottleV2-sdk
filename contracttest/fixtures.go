// Package contracttest contains shared examples for cross-component tests.
package contracttest

import _ "embed"

// HAProxyV1Request is the serialized request consumed by both Core and Agent.
//
//go:embed haproxy-v1-request.json
var HAProxyV1Request []byte

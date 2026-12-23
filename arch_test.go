package sdk_test

import (
	"os/exec"
	"strings"
	"testing"
)

// Check transitive dependencies as well as direct imports, including test packages.
func TestSDKDependencies(t *testing.T) {
	forbidden := []string{
		"database/sql",
		"github.com/jackc/pgx",
		"github.com/looksmm/AxottleV2",
		"github.com/looksmm/AxottleV2-engine",
		"github.com/looksmm/AxottleV2-agent",
		"github.com/looksmm/AxottleV2-web",
	}
	out, err := exec.CommandContext(t.Context(), "go", "list", "-mod=readonly", "-deps", "-test", "./...").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for dep := range strings.Lines(string(out)) {
		name, _, _ := strings.Cut(strings.TrimSpace(dep), " ")
		for _, module := range forbidden {
			if name == module || strings.HasPrefix(name, module+"/") {
				t.Errorf("unexpected SDK dependency: %s", name)
			}
		}
	}
}

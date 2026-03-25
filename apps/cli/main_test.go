package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCLIMissingAPIKey(t *testing.T) {
	cmd := exec.Command("go", "run", ".", "runs", "list")
	cmd.Dir = "N:/codebases/EdgePoint/apps/cli"
	env := os.Environ()
	env = append(env,
		"EDGEPOINT_API_KEY=",
		"EDGEPOINT_API_URL=http://127.0.0.1:1",
	)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit when api key missing")
	}
	if !strings.Contains(string(out), "api-key required") {
		t.Fatalf("expected api-key required error, got: %s", string(out))
	}
}
package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestRefuseMissingKey(t *testing.T) {
	if os.Getenv("RELAY_WORKER_TEST_CHILD") == "1" {
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRefuseMissingKey$")
	cmd.Env = []string{"RELAY_WORKER_TEST_CHILD=1", "RELAY_DB=synthetic-do-not-log"}
	output, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(output), "TMS_API_KEY are required") || strings.Contains(string(output), "synthetic-do-not-log") {
		t.Fatal("did not fail safely")
	}
}

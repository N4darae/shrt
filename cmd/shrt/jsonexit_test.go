package main

import (
	"context"
	"strings"
	"testing"
)

func TestRunJSONExitsAsThePlainRunDoesOnAFinding(t *testing.T) {
	steps := `    - id: a
      call: ThingService/Fetch
      body: {id: thing-1}
    - id: b
      call: ThingService/Fetch
      body: {id: thing-1}
    - id: c
      call: ThingService/Fetch
      body: {id: thing-1}
`
	for _, mode := range []string{"-quiet", "-json"} {
		shortSessionWorkspace(t, &shortSessionBackend{uses: 1, short: true}, steps)
		var err error
		captureStdout(t, func() { err = runRun(context.Background(), []string{"cli-thing-flow", mode}) })
		if exitCodeOf(err) != 1 || !strings.Contains(err.Error(), "finding about the backend") {
			t.Errorf("run %s: a session finding exits 1, got %d: %v", mode, exitCodeOf(err), err)
		}
	}
}

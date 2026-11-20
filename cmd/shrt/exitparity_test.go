package main

import (
	"context"
	"net/http"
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

func TestHollowJSONExitsAsThePlainHollowDoes(t *testing.T) {
	verTServe(t, func(w http.ResponseWriter, r *http.Request) { verTWrite(w, verTOK()) }, false, `apiVersion: shrt/v1
name: empty-read
steps:
    - id: fetch
      call: ThingService/Fetch
      body: {id: thing-1}
      expect:
          - path: error.code
            equals: OK
`)
	if err := runRun(context.Background(), []string{"empty-read", "-quiet"}); err != nil {
		t.Fatal(err)
	}
	writeFile(t, ".shrt/hollow-baseline", "0\n")
	for _, args := range [][]string{
		{"hollow", "-gate", "-baseline", ".shrt/hollow-baseline"},
		{"hollow", "-gate", "-baseline", ".shrt/hollow-baseline", "-json"},
		{"hollow"},
		{"hollow", "-json"},
	} {
		var err error
		captureStdout(t, func() { err = commands["chain"].run(context.Background(), args) })
		if exitCodeOf(err) != 1 {
			t.Errorf("chain %v: a hollow read exits 1 in either format, got %d: %v", args, exitCodeOf(err), err)
		}
	}
}

func TestVerifyRefusesAMistypedVarAsRunDoes(t *testing.T) {
	verTServe(t, func(w http.ResponseWriter, r *http.Request) { verTWrite(w, verTOK("id", "thing-1", "name", "widget")) }, false, `apiVersion: shrt/v1
name: labelled
vars:
    label: widget
steps:
    - id: create
      call: ThingService/Create
      body: {name: "${vars.label}"}
      expect:
          - path: error.code
            equals: OK
`)
	verTApprove(t, "labelled")
	for _, cmd := range []string{"run", "verify"} {
		if out, code := verTShrt(t, cmd, "labelled", "-quiet", "-var", "lable=gizmo"); code != 1 || !strings.Contains(out, "looks mistyped") {
			t.Errorf("%s refuses a mistyped -var, got exit %d:\n%s", cmd, code, out)
		}
	}
}

package main

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestRunAndGateRefuseAHostNotAllowedButDryRunStillResolves(t *testing.T) {
	chdirToFreshCLIWorkspace(t, "http://api.example.test")
	err := runRun(context.Background(), []string{"cli-thing-flow", "-quiet"})
	if err == nil || !strings.Contains(err.Error(), "target.base_url names api.example.test") ||
		!strings.Contains(err.Error(), "nothing was sent") {
		t.Fatalf("run: want a refusal before sending, got %v", err)
	}
	if code := exitCodeOf(err); code != 1 {
		t.Fatalf("run: want exit 1, got %d", code)
	}
	if err := runRun(context.Background(), []string{"cli-thing-flow", "-dry-run", "-quiet"}); err != nil {
		t.Fatalf("run -dry-run sends nothing, so the host does not matter: %v", err)
	}
	if err := runGate(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "allow_hosts") {
		t.Fatalf("gate: want one refusal up front, got %v", err)
	}
}

func TestInitAgainstAHostNotAllowedSaysToAllowItNotToExportCredentials(t *testing.T) {
	chdirToFreshCLIWorkspace(t, "http://api.example.test")
	writeFile(t, ".shrt/config.yaml", `target:
    base_url: http://api.example.test
descriptor:
    file: .shrt/descriptor.binpb
auth:
    call: AuthService/Login
    body: {username: "${env.API_USER}", password: "${env.API_PASSWORD}"}
    token_path: access_token
`)
	for _, exported := range []bool{true, false} {
		if exported {
			t.Setenv("API_USER", "u")
			t.Setenv("API_PASSWORD", "p")
		} else {
			os.Unsetenv("API_USER")
			os.Unsetenv("API_PASSWORD")
		}
		var err error
		out := captureStdout(t, func() {
			err = runInit(context.Background(), []string{"-build=false", "-agents=false", "-force-config", "-base-url", "http://api.example.test"})
		})
		if err != nil || !strings.Contains(out, "allow_hosts") || strings.Contains(out, "Export the login credentials") {
			t.Fatalf("credentials exported %v: want the host refusal first and no credentials advice, got %v:\n%s", exported, err, out)
		}
	}
}

func TestSliceVerifyAndPinRefuseAHostNotAllowedWithExitOne(t *testing.T) {
	chdirToFreshCLIWorkspace(t, "http://api.example.test")
	for name, call := range map[string]func() error{
		"chain slice -verify": func() error {
			return sliceChain(context.Background(), []string{"cli-thing-flow", "-step", "create", "-verify", "-run", "latest"}, nil)
		},
		"chain pin": func() error { return chainPin(context.Background(), []string{"cli-thing-flow"}) },
	} {
		err := call()
		if err == nil || !strings.Contains(err.Error(), "target.base_url names api.example.test") || strings.Contains(err.Error(), "...") {
			t.Fatalf("%s: want the whole refusal before sending, got %v", name, err)
		}
		if code := exitCodeOf(err); code != 1 {
			t.Fatalf("%s: a refusal is exit 1, not a run to repeat, got %d", name, code)
		}
	}
}

package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/N4darae/shrt/config"
)

func TestInitAddsARoleProfileTheSpecNamesAndSaysWhichCredentialsItSkipped(t *testing.T) {
	dir := loginWorkspace(t, "")
	writeFile(t, filepath.Join(dir, "SPEC.md"), "# Clinic\n\nA patient may read only their own records; staff read all.\n")
	defer chdir(t, dir)()
	t.Setenv("PATIENT_USER", "p@example.test")
	t.Setenv("PATIENT_PASSWORD", "4821")
	t.Setenv("WAREHOUSE_USER", "w")
	t.Setenv("WAREHOUSE_PASSWORD", "x")
	out := cliInit(t)
	cfg, err := config.Load(".")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Auth == nil || cfg.Auth.Profiles["patient"] == nil || !strings.Contains(out, "role profile patient") {
		t.Fatalf("SPEC.md names patient and its credentials are exported, so init adds the profile:\n%s", out)
	}
	if _, bogus := cfg.Auth.Profiles["warehouse"]; bogus || !strings.Contains(out, "WAREHOUSE_USER and WAREHOUSE_PASSWORD are set, but no .md file") {
		t.Fatalf("no file names warehouse, so init adds no profile and says why:\n%s", out)
	}
}

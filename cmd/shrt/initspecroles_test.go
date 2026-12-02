package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/catalog/catalogtest"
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
	if cfg.Auth == nil || cfg.Auth.Profiles["patient"] == nil || !strings.Contains(out, "role profile patient") || !strings.Contains(out, "setup:") {
		t.Fatalf("SPEC.md names patient and its credentials are exported, so init adds the profile:\n%s", out)
	}
	if _, bogus := cfg.Auth.Profiles["warehouse"]; bogus || !strings.Contains(out, "WAREHOUSE_USER and WAREHOUSE_PASSWORD are set, but no .md file") {
		t.Fatalf("no file names warehouse, so init adds no profile and says why:\n%s", out)
	}
}

func TestInitGivesARoleTheLoginNamedForItAndKeepsTheOperatorLoginAsDefault(t *testing.T) {
	for _, exported := range []bool{false, true} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, ".shrt", "descriptor.binpb"), string(catalogtest.RolesDescriptor()))
		writeFile(t, filepath.Join(dir, "SPEC.md"), "# Clinic\n\nStaff run the desk; a patient books.\n")
		restore := chdir(t, dir)
		if exported {
			t.Setenv("PATIENT_USER", "p@example.test")
			t.Setenv("PATIENT_PASSWORD", "4821")
		}
		cliInit(t)
		cfg, err := config.Load(".")
		restore()
		if err != nil || cfg.Auth == nil {
			t.Fatalf("init writes auth: %v", err)
		}
		if cfg.Auth.Call != "shrt.roles.v1.AuthService/StaffLogin" {
			t.Fatalf("both logins score alike; the default is the operator's, StaffLogin, got %s", cfg.Auth.Call)
		}
		if !exported {
			continue
		}
		patient := cfg.Auth.Profiles["patient"]
		if patient == nil || patient.Call != "shrt.roles.v1.AuthService/PatientLogin" || patient.Body["pin"] != "${env.PATIENT_PASSWORD}" {
			t.Fatalf("the patient profile logs in through PatientLogin with its pin: %+v", patient)
		}
	}
}

func TestARoleLoginIsNeverASignUpThatAlsoAnswersAToken(t *testing.T) {
	best := catalog.LoginCandidate{Method: &catalog.Method{Name: "Login"}, Score: 8}
	signUp := catalog.LoginCandidate{Method: &catalog.Method{Name: "RegisterPatient"}, Score: 4}
	if got := roleLogin(best, []catalog.LoginCandidate{best, signUp}, "patient"); got.Method.Name != "Login" {
		t.Fatalf("RegisterPatient answers a token but is no login, so the patient logs in through Login: got %s", got.Method.Name)
	}
	login := catalog.LoginCandidate{Method: &catalog.Method{Name: "PatientLogin"}, Score: 8}
	if got := roleLogin(best, []catalog.LoginCandidate{best, signUp, login}, "patient"); got.Method.Name != "PatientLogin" {
		t.Fatalf("PatientLogin is the patient's login: got %s", got.Method.Name)
	}
}

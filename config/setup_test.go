package config

import "testing"

func TestASetupChainRunsWithNoSetupOfItsOwn(t *testing.T) {
	cfg := &Config{Auth: &Auth{Call: "a/Login", Setup: "seed-staff", Profiles: map[string]*Auth{"patient": {Call: "a/PatientLogin", Setup: "seed-patient"}}}}
	clean := cfg.WithoutSetups()
	if clean.Auth.Setup != "" || clean.Auth.Profiles["patient"].Setup != "" {
		t.Fatalf("a setup chain whose own login is refused must not start another setup: %+v", clean.Auth)
	}
	if cfg.Auth.Setup != "seed-staff" || cfg.Auth.Profiles["patient"].Setup != "seed-patient" {
		t.Fatalf("the config the setup was cleared from is left as it was: %+v", cfg.Auth)
	}
	if p := cfg.AuthProfiles()["patient"]; p.Setup != "seed-patient" {
		t.Fatalf("a profile keeps its own setup: %q", p.Setup)
	}
	cfg.Auth.Profiles["nurse"] = &Auth{Call: "a/NurseLogin"}
	if p := cfg.AuthProfiles()["nurse"]; p.Setup != "" {
		t.Fatalf("a profile does not inherit the default profile's setup: %q", p.Setup)
	}
}

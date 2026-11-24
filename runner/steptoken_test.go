package runner_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/config"
	"github.com/N4darae/shrt/runner"
)

func TestAStepSendsATokenAnEarlierStepReceived(t *testing.T) {
	for _, withAuth := range []bool{false, true} {
		var seen []string
		backend := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/Login") {
				if r.Header.Get("Authorization") == "" || !withAuth {
					_, _ = w.Write([]byte(`{"error":{"code":"OK"},"access_token":"tok-FAKE-patient-7"}`))
					return
				}
			}
			seen = append(seen, r.URL.Path+" "+r.Header.Get("Authorization"))
			_, _ = w.Write([]byte(`{"error":{"code":"OK"},"id":"t-1","name":"widget","access_token":"tok-FAKE-staff"}`))
		}
		r := bareRunner(t, backend, func(cfg *config.Config) {
			if withAuth {
				cfg.Auth = &config.Auth{Call: "AuthService/Login", Body: map[string]any{"username": "staff"}, TokenPath: "access_token"}
			}
		})
		c := &chain.Chain{Name: "as-patient", Steps: []*chain.Step{
			{ID: "patient_login", Call: "PartnerAuthService/Login", Body: map[string]any{"username": "patient-7"}, SkipAuth: withAuth},
			{ID: "fetch", Call: "ThingService/Fetch", Body: map[string]any{"id": "t-1"}, AuthToken: "${patient_login.access_token}"},
		}}
		rec := run(t, r, normalized(t, c), runner.Options{Redact: config.DefaultRedact()})
		if last := seen[len(seen)-1]; last != "/shrt.test.v1.ThingService/Fetch Bearer tok-FAKE-patient-7" {
			t.Fatalf("auth %v: fetch carries the patient's token, got %q", withAuth, last)
		}
		if rec.Steps[1].AuthProfile != "auth_token" || strings.Contains(recordText(t, rec), "tok-FAKE-patient-7") {
			t.Fatalf("auth %v: the step records where its token came from and never the token: %q", withAuth, rec.Steps[1].AuthProfile)
		}
	}
	for _, s := range []*chain.Step{
		{ID: "x", Call: "ThingService/Fetch", AuthToken: "tok-literal"},
		{ID: "x", Call: "ThingService/Fetch", AuthToken: "${a.token}", Auth: "patient"},
	} {
		if err := (&chain.Chain{Name: "bad", Steps: []*chain.Step{s}}).Normalize(); err == nil {
			t.Errorf("auth_token %q with auth %q must be refused", s.AuthToken, s.Auth)
		}
	}
}

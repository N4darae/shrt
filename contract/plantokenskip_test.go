package contract_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

func TestPlanSendsNoTokenProbesToACallTheRunnerSendsWithoutAToken(t *testing.T) {
	for _, skipped := range []bool{false, true} {
		opts := contract.PlanOptions{Auth: true, Profiles: []string{"doctor"}}
		if skipped {
			opts.SkipAuth = func(call string) bool { return call == "shrt.flat.v1.ScheduleService/CreateDoctor" }
		}
		p, err := contract.BuildPlanWith([]string{"shrt.flat.v1.ScheduleService/CreateDoctor"}, libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "doc", opts)
		if err != nil {
			t.Fatal(err)
		}
		probes := []string{}
		for _, st := range p.Chain.Steps {
			if strings.Contains(st.ID, "_token") || strings.Contains(st.ID, "_as_") {
				probes = append(probes, st.ID)
			}
		}
		if skipped && len(probes) > 0 {
			t.Fatalf("auth.skip_calls sends CreateDoctor with no token, so a missing or bad token cannot be refused: %v", probes)
		}
		if !skipped && len(probes) == 0 {
			t.Fatalf("CreateDoctor sends the default token, so it gets the token probes")
		}
	}
}

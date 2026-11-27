package contract_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func TestPlanAssertsAnIDItsSummarySaysTheCallCreates(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	for _, tc := range []struct {
		summary string
		want    bool
	}{
		{"books a slot, creating a booking", true},
		{"books a slot, creating a booking when the slot is free", false},
		{"books a slot", false},
		{"books a slot; if the slot is free, creates a booking", false},
	} {
		overlay := strings.Replace(flatSlotsOverlay, "summary: books a slot", "summary: "+tc.summary, 1)
		p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Book", libraryFrom(t, overlay), catalogtest.Flat(), "book")
		if err != nil {
			t.Fatal(err)
		}
		st, ok := p.Chain.Step("book")
		if !ok {
			t.Fatalf("no book step: %+v", p.Chain.Steps)
		}
		got := false
		for _, e := range st.Expect {
			got = got || e.Path == "booking_id" && e.NotEmpty
		}
		if got != tc.want {
			t.Fatalf("summary %q: booking_id not_empty asserted %v, want %v: a call its summary says creates a booking "+
				"answers the booking's id, unless it creates one only sometimes", tc.summary, got, tc.want)
		}
	}
}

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
		overlay := strings.Replace(unconsumedBookings(), "summary: books a slot", "summary: "+tc.summary, 1)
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

func TestPlanAssertsAnIDAnotherContractTakesFrom(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := unconsumedBookings() + `    shrt.flat.v1.ScheduleService/GetBooking:
        summary: reads one booking
        required: [booking_id]
        fields:
            booking_id:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        status: draft
`
	for _, tc := range []struct {
		overlay string
		want    bool
	}{
		{overlay, true},
		{unconsumedBookings(), false},
		{strings.Replace(overlay, "booking_id: the booking made", "booking_id: the booking made, empty when the slot is full", 1), false},
	} {
		p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Book", libraryFrom(t, tc.overlay), catalogtest.Flat(), "book")
		if err != nil {
			t.Fatal(err)
		}
		st, _ := p.Chain.Step("book")
		got := false
		for _, e := range st.Expect {
			got = got || e.Path == "booking_id" && e.NotEmpty
		}
		if got != tc.want {
			t.Fatalf("booking_id not_empty asserted %v, want %v: GetBooking takes booking_id from Book, so Book answers it on success", got, tc.want)
		}
	}
}

func unconsumedBookings() string {
	return flatSlotsOverlay[:strings.Index(flatSlotsOverlay, "    shrt.flat.v1.ScheduleService/Confirm:")]
}

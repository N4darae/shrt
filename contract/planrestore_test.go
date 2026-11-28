package contract_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

const flatRestoreOverlay = flatStatesOverlay + `    shrt.flat.v1.ScheduleService/GetSlot:
        summary: reads one slot with the places it has left
        required: [slot_id]
        fields:
            slot_id:
                from: shrt.flat.v1.ScheduleService/OpenSlot->slot_id
        status: draft
`

func restoreOverlay() string {
	return strings.Replace(flatRestoreOverlay, `        terminal:
            status: BOOKING_STATUS_CANCELLED after success`, `        failures:
            - reason: INVALID_STATE
              when: the booking is BOOKING_STATUS_CANCELLED
        effects:
            places_left: {restore: BOOKING_STATUS_BOOKED}
        terminal:
            status: BOOKING_STATUS_CANCELLED after success`, 1)
}

func TestPlanAssertsARestoredLevelAgainstItsReadingBeforeTheWriteThatTookIt(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Cancel", libraryFrom(t, restoreOverlay()), catalogtest.Flat(), "cancel")
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, st := range p.Chain.Steps {
		ids = append(ids, st.ID)
	}
	before, after := slices.Index(ids, "get_slot_before_book"), slices.Index(ids, "get_slot_after_cancel")
	if before < 0 || after < 0 || before > slices.Index(ids, "book") || after < slices.Index(ids, "cancel") {
		t.Fatalf("Cancel restores places_left from BOOKED, the only state it does not refuse, so the plan reads the slot "+
			"before book took a place and again after cancel: %v\n%s", ids, strings.Join(p.Notes, "\n"))
	}
	first, _ := p.Chain.Step("get_slot_before_book")
	if contract.AssertsOnlyVerdict(first) {
		t.Fatalf("get_slot_before_book must assert the slot it read, or chain lint -strict fails it: %+v", first.Expect)
	}
	read, _ := p.Chain.Step("get_slot_after_cancel")
	want := "${get_slot_before_book.slot.places_left}"
	found := false
	for _, e := range read.Expect {
		found = found || e.Path == "slot.places_left" && fmt.Sprint(e.Equals) == want
	}
	if !found {
		t.Fatalf("get_slot_after_cancel must assert slot.places_left equals %s: %+v", want, read.Expect)
	}
	for _, n := range p.Notes {
		if strings.Contains(n, "no step asserts effects") {
			t.Fatalf("the restore is asserted, so no gap may say otherwise: %s", n)
		}
	}
}

func TestPlanDoesNotAssertARestoreWhenTheRecordMayBeInAnotherState(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(restoreOverlay(), `        failures:
            - reason: INVALID_STATE
              when: the booking is BOOKING_STATUS_CANCELLED
        effects:`, `        effects:`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Cancel", libraryFrom(t, overlay), catalogtest.Flat(), "cancel")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Chain.Step("get_slot_after_cancel"); ok {
		t.Fatalf("nothing says the booking is BOOKED when cancel runs, so its restore cannot be asserted")
	}
}

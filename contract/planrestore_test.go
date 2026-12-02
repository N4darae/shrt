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
            remaining_capacity: {restore: BOOKING_STATUS_BOOKED}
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
		t.Fatalf("Cancel restores remaining_capacity from BOOKED, the only state it does not refuse, so the plan reads the slot "+
			"before book took a place and again after cancel: %v\n%s", ids, strings.Join(p.Notes, "\n"))
	}
	first, _ := p.Chain.Step("get_slot_before_book")
	if contract.AssertsOnlyVerdict(first) {
		t.Fatalf("get_slot_before_book must assert the slot it read, or chain lint -strict fails it: %+v", first.Expect)
	}
	read, _ := p.Chain.Step("get_slot_after_cancel")
	want := "${get_slot_before_book.slot.remaining_capacity}"
	found := false
	for _, e := range read.Expect {
		found = found || e.Path == "slot.remaining_capacity" && fmt.Sprint(e.Equals) == want
	}
	if !found {
		t.Fatalf("get_slot_after_cancel must assert slot.remaining_capacity equals %s: %+v", want, read.Expect)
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

func TestPlanAssertsTheRestoreOfTheRpcABatchActsAs(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := restoreOverlay() + `    shrt.flat.v1.ScheduleService/CancelMany:
        summary: cancels several bookings, each exactly as Cancel would
        required: [booking_ids]
        fields:
            booking_ids:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        status: draft
`
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/CancelMany", libraryFrom(t, overlay), catalogtest.Flat(), "many")
	if err != nil {
		t.Fatal(err)
	}
	read, found := p.Chain.Step("get_slot_after_cancel_many")
	if !found {
		ids := []string{}
		for _, st := range p.Chain.Steps {
			ids = append(ids, st.ID)
		}
		t.Fatalf("CancelMany cancels each booking as Cancel would, and Cancel gives remaining_capacity back, so the slot must be "+
			"read back after it: %v\n%s", ids, strings.Join(p.Notes, "\n"))
	}
	found = false
	for _, e := range read.Expect {
		found = found || e.Path == "slot.remaining_capacity" && fmt.Sprint(e.Equals) == "${get_slot_before_book.slot.remaining_capacity}"
	}
	if !found {
		t.Fatalf("get_slot_after_cancel_many must assert remaining_capacity is back: %+v", read.Expect)
	}
}

func TestPlanRefusesABatchInAStateWithTheRecordStillInAList(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := restoreOverlay() + `    shrt.flat.v1.ScheduleService/CancelMany:
        summary: cancels several bookings
        required: [booking_ids]
        fields:
            booking_ids:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        failures:
            - reason: INVALID_STATE
              when: a booking is BOOKING_STATUS_CANCELLED
        status: draft
`
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/CancelMany", libraryFrom(t, overlay), catalogtest.Flat(), "many")
	if err != nil {
		t.Fatal(err)
	}
	st, found := p.Chain.Step("cancel_many_when_cancelled")
	if !found {
		t.Fatalf("no state refusal planned:\n%s", strings.Join(p.Notes, "\n"))
	}
	if ids, list := st.Body["booking_ids"].([]any); !list || len(ids) != 1 {
		t.Fatalf("booking_ids is repeated, so the refused batch sends the cancelled booking in a list: %#v", st.Body["booking_ids"])
	}
}

func TestPlanBorrowsTheRestoreOfTheRpcABatchActsAsBesideItsOwnEffects(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := restoreOverlay() + `    shrt.flat.v1.ScheduleService/CancelMany:
        summary: cancels several bookings, each exactly as Cancel would
        required: [booking_ids]
        fields:
            booking_ids:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        effects:
            booking_ids: per_item
        status: draft
`
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/CancelMany", libraryFrom(t, overlay), catalogtest.Flat(), "many")
	if err != nil {
		t.Fatal(err)
	}
	if _, found := p.Chain.Step("get_slot_after_cancel_many"); !found {
		t.Fatalf("CancelMany states only per_item itself, so the restore it borrows from Cancel is still asserted:\n%s", strings.Join(p.Notes, "\n"))
	}
}

func TestEffectsActingAsMergeTheBorrowedRpcsUnderTheOwn(t *testing.T) {
	overlay := restoreOverlay() + `    shrt.flat.v1.ScheduleService/CancelMany:
        summary: cancels several bookings, each exactly as Cancel would
        required: [booking_ids]
        fields:
            booking_ids:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        effects:
            booking_ids: per_item
        status: draft
`
	got := contract.EffectsActingAs(libraryFrom(t, overlay), catalogtest.Flat(), "shrt.flat.v1.ScheduleService/CancelMany")
	if got["booking_ids"] == nil || got["remaining_capacity"] == nil || got["remaining_capacity"].Restore != "BOOKING_STATUS_BOOKED" {
		t.Fatalf("CancelMany states per_item and borrows Cancel's restore of remaining_capacity, which attribution reads too: %v", got)
	}
}

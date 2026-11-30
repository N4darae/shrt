package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

const flatIDBatchOverlay = flatStatesOverlay + `    shrt.flat.v1.ScheduleService/CancelMany:
        summary: cancels several bookings, each exactly as Cancel would
        required: [booking_ids]
        fields:
            booking_ids:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        effects:
            booking_ids: per_item
        status: draft
`

func idBatchOverlay() string {
	return strings.Replace(flatIDBatchOverlay, `        terminal:
            status: BOOKING_STATUS_CANCELLED after success`, `        failures:
            - reason: NOT_FOUND
              when: no booking has this booking_id
        terminal:
            status: BOOKING_STATUS_CANCELLED after success`, 1)
}

func planIDBatch(t *testing.T, overlay string) *contract.Plan {
	t.Helper()
	path, ok, item := chain.EnvelopePath(), chain.EnvelopeOK(), chain.ItemEnvelope()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	chain.ApplyItemEnvelope("items[].result.code")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok); chain.ApplyItemEnvelope(item) })
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/CancelMany", libraryFrom(t, overlay), catalogtest.Flat(), "many")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPlanSendsABatchOfIDsWithAnUnknownOneInTheMiddle(t *testing.T) {
	p := planIDBatch(t, idBatchOverlay())
	probe, found := p.Chain.Step("cancel_many_partial")
	if !found {
		t.Fatalf("booking_ids is per_item and Cancel, which CancelMany acts as, declares NOT_FOUND for an unknown booking, "+
			"so the plan sends a batch with an unknown id in the middle:\n%s", strings.Join(p.Notes, "\n"))
	}
	ids, _ := probe.Body["booking_ids"].([]any)
	if len(ids) != 3 || !strings.HasSuffix(fmt.Sprint(ids[1]), "-unknown") || ids[0] == ids[2] {
		t.Fatalf("the batch sends two bookings of its own around an unknown id: %#v", probe.Body["booking_ids"])
	}
	for _, id := range []any{ids[0], ids[2]} {
		if strings.Contains(fmt.Sprint(id), "${book.") {
			t.Fatalf("the target already cancelled book, so an applied line must name a booking of the probe's own: %v", id)
		}
	}
	got := map[string]string{}
	for _, e := range probe.Expect {
		got[e.Path] = fmt.Sprint(e.Equals)
	}
	if got["result.code"] != "SUCCESS" || got["items.0.result.code"] != "SUCCESS" || got["items.1.result.code"] != "NOT_FOUND" ||
		got["items.2.result.code"] != "SUCCESS" {
		t.Fatalf("the unknown line is refused with NOT_FOUND on its own result and the lines around it are applied: %+v", probe.Expect)
	}
	for _, n := range p.Notes {
		if strings.Contains(n, "per_item") && strings.Contains(n, "no step asserts") {
			t.Fatalf("the batch probe asserts per_item, so no gap may say otherwise: %s", n)
		}
	}
}

func TestPlanSendsNoBatchOfIDsWithoutANotFoundFailure(t *testing.T) {
	p := planIDBatch(t, flatIDBatchOverlay)
	if _, found := p.Chain.Step("cancel_many_partial"); found {
		t.Fatal("nothing declares what an unknown booking id answers, so no line of a batch can be expected refused")
	}
}

func TestEachRecordOfAnIDBatchGetsAParentOfItsOwnWhenAnAlreadyFailureNamesIt(t *testing.T) {
	overlay := strings.Replace(idBatchOverlay(), `        exports:
            booking_id: the booking made`, `        failures:
            - reason: ALREADY_BOOKED
              when: the caller already holds a booking in this slot
        exports:
            booking_id: the booking made`, 1)
	p := planIDBatch(t, overlay)
	slots := map[string]bool{}
	for _, st := range p.Chain.Steps {
		if st.Call == "shrt.flat.v1.ScheduleService/Book" && strings.Contains(st.ID, "partial") {
			slots[fmt.Sprint(st.Body["slot_id"])] = true
		}
	}
	if len(slots) != 2 || slots["${open_slot.slot_id}"] {
		t.Fatalf("Book is refused when the caller already holds a booking in this slot, so each booking of the batch "+
			"books a slot of its own: %v", slots)
	}
}

func TestPlanAssertsEachIDOfABatchOnItsOwnResult(t *testing.T) {
	p := planIDBatch(t, strings.Replace(flatIDBatchOverlay, `            booking_ids: per_item
`, `            booking_ids: per_item
        exports:
            items: one result per id
`, 1))
	st, _ := p.Chain.Step("cancel_many")
	got := map[string]string{}
	for _, e := range st.Expect {
		got[e.Path] = fmt.Sprint(e.Equals)
	}
	if got["items.0.result.code"] != "SUCCESS" || got["items.0.booking_id"] != "${book.booking_id}" {
		t.Fatalf("CancelMany answers one item per id, so the plan asserts the item's own verdict and the id it names, "+
			"or chain lint -strict fails the step for asserting only the verdict: %+v", st.Expect)
	}
	if contract.AssertsOnlyVerdict(st) {
		t.Fatalf("cancel_many must assert more than the verdict: %+v", st.Expect)
	}
}

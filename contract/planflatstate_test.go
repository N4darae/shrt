package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

const flatStatesOverlay = flatSlotsOverlay + `    shrt.flat.v1.ScheduleService/GetBooking:
        summary: reads one booking with its status
        required: [booking_id]
        fields:
            booking_id:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        status: draft
    shrt.flat.v1.ScheduleService/Cancel:
        summary: cancels a BOOKED booking
        required: [booking_id, reason]
        fields:
            booking_id:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
            reason:
                value: no longer needed
        terminal:
            status: BOOKING_STATUS_CANCELLED after success
        status: draft
    shrt.flat.v1.ScheduleService/Attend:
        summary: records that the patient came to a BOOKED booking
        required: [booking_id]
        fields:
            booking_id:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        failures:
            - reason: INVALID_STATE
              when: the booking is BOOKING_STATUS_CANCELLED
        exports:
            visit_id: the visit recorded
        status: draft
`

func TestPlanRefusesAStateOfARecordWhoseWriteAnswersOnlyItsID(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", libraryFrom(t, flatStatesOverlay), catalogtest.Flat(), "attend")
	if err != nil {
		t.Fatal(err)
	}
	var move, refused, fixture string
	for _, st := range p.Chain.Steps {
		switch {
		case st.Call == "shrt.flat.v1.ScheduleService/Cancel":
			move = st.ID
			if st.Body["reason"] != "no longer needed" {
				t.Fatalf("%s must send the contract's reason, or the move itself is refused: %v", st.ID, st.Body)
			}
			got := map[string]string{}
			for _, e := range st.Expect {
				got[e.Path] = fmt.Sprint(e.Equals)
			}
			if got["status"] != "BOOKING_STATUS_CANCELLED" {
				t.Fatalf("%s answers its status flat, so it must assert status is BOOKING_STATUS_CANCELLED: %+v", st.ID, st.Expect)
			}
			fixture = fmt.Sprint(st.Body["booking_id"])
		case st.Call == "shrt.flat.v1.ScheduleService/Attend" && st.ID != "attend" && strings.Contains(st.ID, "cancelled"):
			refused = st.ID
			got := map[string]string{}
			for _, e := range st.Expect {
				got[e.Path] = fmt.Sprint(e.Equals)
			}
			if got["result.code"] != "INVALID_STATE" {
				t.Fatalf("%s must expect INVALID_STATE: %+v", st.ID, st.Expect)
			}
			if fmt.Sprint(st.Body["booking_id"]) != fixture {
				t.Fatalf("%s must attend the booking %s cancelled (%s), got %v", st.ID, move, fixture, st.Body["booking_id"])
			}
		}
	}
	for _, st := range p.Chain.Steps {
		if strings.Contains(st.ID, "attend_to_") {
			t.Fatalf("Attend answers no status, so %s cannot be what moves a booking to a state", st.ID)
		}
	}
	if move == "" || refused == "" {
		ids := []string{}
		for _, st := range p.Chain.Steps {
			ids = append(ids, st.ID)
		}
		t.Fatalf("Attend declares INVALID_STATE for a cancelled booking and Cancel moves one there, so the plan must "+
			"cancel a booking of its own and expect Attend on it refused, though Book answers only booking_id: %v\n%s",
			ids, strings.Join(p.Notes, "\n"))
	}
}

func TestPlanDoesNotTakeAWriteThatAnswersNoStatusForAMove(t *testing.T) {
	overlay := strings.Replace(flatStatesOverlay, "when: the booking is BOOKING_STATUS_CANCELLED", "when: the booking is BOOKING_STATUS_BOOKED", 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", libraryFrom(t, overlay), catalogtest.Flat(), "attend")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Chain.Steps {
		if strings.Contains(st.ID, "_to_booked") {
			t.Fatalf("Attend's summary mentions a BOOKED booking, but it answers no status, so %s does not move one there", st.ID)
		}
	}
}

func TestPlanRefusesTheFirstOfTheNamedStatesItCanReach(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatStatesOverlay, "when: the booking is BOOKING_STATUS_CANCELLED",
		"when: the booking is BOOKING_STATUS_BOOKED or BOOKING_STATUS_CANCELLED", 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", libraryFrom(t, overlay), catalogtest.Flat(), "attend")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Chain.Step("attend_when_cancelled"); !ok {
		t.Fatalf("INVALID_STATE names BOOKED, which no write moves a booking to, and CANCELLED, which Cancel does, so "+
			"the plan must probe Attend on a cancelled booking:\n%s", strings.Join(p.Notes, "\n"))
	}
}

func TestPlanDoesNotPrepareARecordItMovedIntoTheStateTheTargetMustRefuse(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatStatesOverlay, `        summary: records that the patient came to a BOOKED booking
        required: [booking_id]`, `        summary: records that the patient came to a BOOKED booking
        required: [booking_id]
        needs: [shrt.flat.v1.ScheduleService/Confirm]`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", libraryFrom(t, overlay), catalogtest.Flat(), "attend")
	if err != nil {
		t.Fatal(err)
	}
	fixture := ""
	for _, st := range p.Chain.Steps {
		if st.Call == "shrt.flat.v1.ScheduleService/Cancel" {
			fixture = strings.TrimSuffix(strings.TrimPrefix(fmt.Sprint(st.Body["booking_id"]), "${"), ".booking_id}")
		}
	}
	if fixture == "" {
		t.Fatalf("no Cancel step moves a booking to CANCELLED:\n%s", strings.Join(p.Notes, "\n"))
	}
	for _, st := range p.Chain.Steps {
		if st.Call == "shrt.flat.v1.ScheduleService/Confirm" && strings.Contains(fmt.Sprint(st.Body), "${"+fixture+".") {
			t.Fatalf("%s confirms %s, the booking cancelled so Attend is refused on it: Attend needs Confirm, but a "+
				"booking prepared for it is no longer in the state the probe is about", st.ID, fixture)
		}
	}
}

func TestPlanRefusesEveryNamedStateItCanReachIncludingTheOneTheRecordStartsIn(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatStatesOverlay, "when: the booking is BOOKING_STATUS_CANCELLED",
		"when: the booking is BOOKING_STATUS_BOOKED or BOOKING_STATUS_CANCELLED", 1)
	overlay = strings.Replace(overlay, "summary: books a slot", "summary: books a slot, leaving a BOOKING_STATUS_BOOKED booking", 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", libraryFrom(t, overlay), catalogtest.Flat(), "attend")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"attend_when_booked", "attend_when_cancelled"} {
		if _, ok := p.Chain.Step(id); !ok {
			t.Fatalf("INVALID_STATE names BOOKED, the state Book leaves a booking in, and CANCELLED, which Cancel reaches, so "+
				"both are probed; no %s:\n%s", id, strings.Join(p.Notes, "\n"))
		}
	}
	booked, _ := p.Chain.Step("attend_when_booked")
	fixture := strings.TrimSuffix(strings.TrimPrefix(fmt.Sprint(booked.Body["booking_id"]), "${"), ".booking_id}")
	for _, st := range p.Chain.Steps {
		if st.ID != booked.ID && !strings.HasPrefix(st.Call, "shrt.flat.v1.ScheduleService/Get") && strings.Contains(fmt.Sprint(st.Body), "${"+fixture+".") {
			t.Fatalf("%s is a fresh booking for attend_when_booked, so nothing but reads may act on it: %s does", fixture, st.ID)
		}
	}
}

func TestPlanAssertsTheOneStateAFlatStatusFactNames(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Cancel", libraryFrom(t, flatStatesOverlay), catalogtest.Flat(), "cancel")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := p.Chain.Step("cancel")
	for _, e := range st.Expect {
		if e.Path == "status" && fmt.Sprint(e.Equals) == "BOOKING_STATUS_CANCELLED" {
			return
		}
	}
	t.Fatalf("Cancel's terminal names BOOKING_STATUS_CANCELLED for status, so the plan asserts that value, not only that one came back: %+v", st.Expect)
}

func TestPlanAssertsATimestampAReadAnswersAsTheOneItsRecordWasSent(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/GetSlot", libraryFrom(t, flatRestoreOverlay), catalogtest.Flat(), "slot")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := p.Chain.Step("get_slot")
	for _, e := range st.Expect {
		if e.Path == "slot.starts_at" && fmt.Sprint(e.Equals) == "${steps.open_slot.request.starts_at}" {
			return
		}
	}
	t.Fatalf("open_slot sent starts_at, so the slot read back answers that one: %+v", st.Expect)
}

func TestATimestampMovedByALaterWriteIsAssertedAsThatWriteSentIt(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatRestoreOverlay, `    shrt.flat.v1.ScheduleService/GetSlot:
        summary: reads one slot with the places it has left
        required: [slot_id]`, `    shrt.flat.v1.ScheduleService/Reschedule:
        summary: moves a slot to another time
        required: [slot_id, starts_at]
        fields:
            slot_id:
                from: shrt.flat.v1.ScheduleService/OpenSlot->slot_id
            starts_at:
                value: ${nowunix+259200}
        status: draft
    shrt.flat.v1.ScheduleService/GetSlot:
        summary: reads one slot with the places it has left
        required: [slot_id]
        needs: [shrt.flat.v1.ScheduleService/Reschedule]`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/GetSlot", libraryFrom(t, overlay), catalogtest.Flat(), "slot")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := p.Chain.Step("get_slot")
	for _, e := range st.Expect {
		if e.Path == "slot.starts_at" {
			if fmt.Sprint(e.Equals) != "${steps.reschedule.request.starts_at}" {
				t.Fatalf("reschedule moved the slot after open_slot made it, so the read answers reschedule's starts_at: %v", e.Equals)
			}
			return
		}
	}
	t.Fatalf("slot.starts_at is asserted: %+v", st.Expect)
}

func TestAStatusFactThatNegatesOrHedgesAStateAssertsNone(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	for text, want := range map[string]string{
		"BOOKING_STATUS_CANCELLED after success":            "BOOKING_STATUS_CANCELLED",
		"the booking's status after the call, never booked": "",
		"the status it now has, e.g. BOOKED":                "",
		"BOOKING_STATUS_BOOKED until Cancel runs":           "",
	} {
		overlay := strings.Replace(flatStatesOverlay, "status: BOOKING_STATUS_CANCELLED after success", "status: "+text, 1)
		p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Cancel", libraryFrom(t, overlay), catalogtest.Flat(), "cancel")
		if err != nil {
			t.Fatal(err)
		}
		st, _ := p.Chain.Step("cancel")
		got := ""
		for _, e := range st.Expect {
			if e.Path == "status" && e.Equals != nil {
				got = fmt.Sprint(e.Equals)
			}
		}
		if got != want {
			t.Errorf("%q: want status equals %q, got %q", text, want, got)
		}
	}
}

func TestPlanAssertsAFactStatedEqualToAnEarlierRecordsField(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatStatesOverlay, "visit_id: the visit recorded", "visit_id: equals the booking's booking_id", 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", libraryFrom(t, overlay), catalogtest.Flat(), "attend")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := p.Chain.Step("attend")
	for _, e := range st.Expect {
		if e.Path == "visit_id" && fmt.Sprint(e.Equals) == "${book.booking_id}" {
			return
		}
	}
	t.Fatalf("attend reads book, which answers booking_id, so visit_id is asserted equal to it: %+v", st.Expect)
}

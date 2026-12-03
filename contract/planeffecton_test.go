package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func onOverlay(attend string) string {
	overlay := strings.Replace(flatRestoreOverlay, `        exports:
            slot_id: the slot opened`, `        effects:
            held: zero
        exports:
            slot_id: the slot opened`, 1)
	overlay = strings.Replace(overlay, `        exports:
            booking_id: the booking made`, `        effects:
            held: none
        exports:
            booking_id: the booking made`, 1)
	return strings.Replace(overlay, `        exports:
            visit_id: the visit recorded`, `        effects:
            held: `+attend+`
        exports:
            visit_id: the visit recorded`, 1)
}

func TestPlanTracksALevelOnARecordReachedUpTheWiring(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	lib := libraryFrom(t, onOverlay("{increase: shrt.flat.v1.ScheduleService/OpenSlot->capacity, on: shrt.flat.v1.ScheduleService/OpenSlot}"))
	for _, is := range contract.LintAll(lib, catalogtest.Flat(), nil) {
		if strings.Contains(is.Field, "effects") {
			t.Fatalf("Attend reaches the slot through book, and GetSlot answers held: %+v", is)
		}
	}
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", lib, catalogtest.Flat(), "attend")
	if err != nil {
		t.Fatal(err)
	}
	after, found := p.Chain.Step("get_slot_after_attend")
	if !found {
		ids := []string{}
		for _, st := range p.Chain.Steps {
			ids = append(ids, st.ID)
		}
		t.Fatalf("attend moves the slot's held, so the slot is read after it: %v\n%s", ids, strings.Join(p.Notes, "\n"))
	}
	for _, e := range after.Expect {
		if e.Path == "slot.held" && fmt.Sprint(e.Equals) == "3" {
			return
		}
	}
	t.Fatalf("held starts at 0, book leaves it, attend adds open_slot's capacity 3: %+v", after.Expect)
}

func TestContractLintRefusesARecordTheWiringDoesNotReach(t *testing.T) {
	lib := libraryFrom(t, onOverlay("{increase: shrt.flat.v1.ScheduleService/OpenSlot->capacity, on: shrt.flat.v1.ScheduleService/CreateDoctor}"))
	for _, is := range contract.LintAll(lib, catalogtest.Flat(), nil) {
		if strings.Contains(is.Field, "effects.held") {
			return
		}
	}
	t.Fatal("no read rpc answers held for a doctor, so on: CreateDoctor is refused")
}

func TestContractLintNamesTheOnARecordReachedUpTheWiringNeeds(t *testing.T) {
	lib := libraryFrom(t, onOverlay("{increase: shrt.flat.v1.ScheduleService/OpenSlot->capacity}"))
	for _, is := range contract.LintAll(lib, catalogtest.Flat(), nil) {
		if strings.Contains(is.Field, "effects.held") {
			if !strings.Contains(is.Message, "here on: shrt.flat.v1.ScheduleService/OpenSlot") {
				t.Fatalf("the slot is reached through book and GetSlot answers held, so the refusal names on: OpenSlot: %s", is.Message)
			}
			return
		}
	}
	t.Fatal("another call's number without on: is refused")
}

func TestAnEffectMayMoveALevelByAWholeNumber(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatRestoreOverlay, `        exports:
            slot_id: the slot opened`, `        effects:
            held: zero
        exports:
            slot_id: the slot opened`, 1)
	overlay = strings.Replace(overlay, `        exports:
            booking_id: the booking made`, `        effects:
            held: {increase: 1}
        exports:
            booking_id: the booking made`, 1)
	lib := libraryFrom(t, overlay)
	for _, is := range contract.LintAll(lib, catalogtest.Flat(), nil) {
		if strings.Contains(is.Field, "effects") {
			t.Fatalf("a booking holds one place, so increase: 1 is a valid effect: %+v", is)
		}
	}
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Book", lib, catalogtest.Flat(), "book")
	if err != nil {
		t.Fatal(err)
	}
	after, found := p.Chain.Step("get_slot_after_book")
	if !found {
		t.Fatalf("book moves held, so the slot is read after it:\n%s", strings.Join(p.Notes, "\n"))
	}
	for _, e := range after.Expect {
		if e.Path == "slot.held" && fmt.Sprint(e.Equals) == "1" {
			return
		}
	}
	t.Fatalf("held starts at 0 and book adds 1: %+v", after.Expect)
}

func TestALevelMayStartAtANumberItsCreateSent(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatRestoreOverlay, `        exports:
            slot_id: the slot opened`, `        effects:
            remaining_capacity: {starts: capacity}
        exports:
            slot_id: the slot opened`, 1)
	overlay = strings.Replace(overlay, `        exports:
            booking_id: the booking made`, `        effects:
            remaining_capacity: {decrease: 1}
        exports:
            booking_id: the booking made`, 1)
	lib := libraryFrom(t, overlay)
	for _, is := range contract.LintAll(lib, catalogtest.Flat(), nil) {
		if strings.Contains(is.Field, "effects") {
			t.Fatalf("a slot starts with its capacity left, and GetSlot answers it: %+v", is)
		}
	}
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Book", lib, catalogtest.Flat(), "book")
	if err != nil {
		t.Fatal(err)
	}
	after, _ := p.Chain.Step("get_slot_after_book")
	for _, e := range after.Expect {
		if e.Path == "slot.remaining_capacity" && fmt.Sprint(e.Equals) == "2" {
			return
		}
	}
	t.Fatalf("open_slot sent capacity 3 and book takes 1, so 2 are left: %+v\n%s", after, strings.Join(p.Notes, "\n"))
}

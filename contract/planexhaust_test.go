package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func TestPlanUsesUpALevelTheContractRefusesAtZeroAndCallsOnceMore(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatRestoreOverlay, `        summary: books a slot
        required: [slot_id]
        fields:
            slot_id:
                from: shrt.flat.v1.ScheduleService/OpenSlot->slot_id`, `        summary: books a slot, which then has one place fewer
        required: [slot_id]
        fields:
            slot_id:
                from: shrt.flat.v1.ScheduleService/OpenSlot->slot_id
        failures:
            - reason: SLOT_FULL
              when: the slot's remaining_capacity is 0`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Book", libraryFrom(t, overlay), catalogtest.Flat(), "book")
	if err != nil {
		t.Fatal(err)
	}
	slot, fills, refused := "", 0, ""
	for _, st := range p.Chain.Steps {
		if st.Call == "shrt.flat.v1.ScheduleService/OpenSlot" && fmt.Sprint(st.Body["capacity"]) == "1" {
			slot = st.ID
		}
		if st.Call != "shrt.flat.v1.ScheduleService/Book" || slot == "" || fmt.Sprint(st.Body["slot_id"]) != "${"+slot+".slot_id}" {
			continue
		}
		code := ""
		for _, e := range st.Expect {
			if e.Path == "result.code" {
				code = fmt.Sprint(e.Equals)
			}
		}
		switch code {
		case "SUCCESS":
			if refused != "" {
				t.Fatalf("%s books the full slot after %s was refused on it", st.ID, refused)
			}
			fills++
		case "SLOT_FULL":
			refused = st.ID
		}
	}
	if slot == "" || fills != 1 || refused == "" {
		ids := []string{}
		for _, st := range p.Chain.Steps {
			ids = append(ids, st.ID)
		}
		t.Fatalf("OpenSlot's capacity is at least 1 and Book is SLOT_FULL when remaining_capacity is 0, so the plan opens a slot "+
			"with capacity 1, books it once and expects the next booking refused: slot %q, %d fill(s), refused %q\n%v\n%s",
			slot, fills, refused, ids, strings.Join(p.Notes, "\n"))
	}
}

func TestPlanDoesNotTakeAMalformedRequestForAShortage(t *testing.T) {
	overlay := strings.Replace(flatSlotsOverlay, `        summary: creates a doctor
        required: [full_name]`, `        summary: creates a doctor
        required: [full_name]
        failures:
            - reason: INVALID_ARGUMENT
              field: full_name
              when: full_name is empty or more than 80 characters`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/CreateDoctor", libraryFrom(t, overlay), catalogtest.Flat(), "doc")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range p.GapNotes() {
		if strings.Contains(g, "no quantity field") {
			t.Fatalf("more than 80 characters is a malformed name, not more than there is of something: %s", g)
		}
	}
}

func TestPlanDoesNotAskToDeclareAMalformedRefusalForAWiredID(t *testing.T) {
	for _, tc := range []struct {
		rpc, field string
		want       bool
	}{
		{"shrt.flat.v1.ScheduleService/ListSlots", "doctor_id", false},
		{"shrt.flat.v1.ScheduleService/CreateDoctor", "full_name", true},
	} {
		p, err := contract.BuildPlan(tc.rpc, libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "x")
		if err != nil {
			t.Fatal(err)
		}
		got := false
		for _, g := range p.GapNotes() {
			got = got || strings.Contains(g, tc.field+" is required, but no invalid_argument failure")
		}
		if got != tc.want {
			t.Fatalf("%s: gap asking to declare a malformed refusal for %s = %v, want %v: an id wired from: another rpc is "+
				"looked up like any other, and the contract need not say an empty one is malformed", tc.rpc, tc.field, got, tc.want)
		}
	}
}

func TestNoMissingFieldGapForANumberWhoseZeroIsAlreadyRefused(t *testing.T) {
	overlay := strings.Replace(flatSlotsOverlay, `        exports:
            slot_id: the slot opened`, `        failures:
            - reason: BAD_CAPACITY
              field: capacity
              when: capacity is zero or negative
        exports:
            slot_id: the slot opened`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/OpenSlot", libraryFrom(t, overlay), catalogtest.Flat(), "x")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range p.GapNotes() {
		if strings.Contains(g, "required, but no invalid_argument failure") && strings.Contains(g, "capacity") {
			t.Fatalf("a missing capacity is 0 on the wire, which BAD_CAPACITY's probe already sends: %s", g)
		}
	}
}

func TestTheMinimumProbeTakesTheStrictestStatedMinimum(t *testing.T) {
	overlay := strings.Replace(flatSlotsOverlay, `                note: at least 1, at most 20`, `                note: at least 5, at most 20`, 1)
	overlay = strings.Replace(overlay, `        exports:
            slot_id: the slot opened`, `        failures:
            - reason: BAD_CAPACITY
              field: capacity
              when: capacity is zero or negative
        exports:
            slot_id: the slot opened`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/OpenSlot", libraryFrom(t, overlay), catalogtest.Flat(), "x")
	if err != nil {
		t.Fatal(err)
	}
	st, ok := p.Chain.Step("open_slot_capacity_min")
	if !ok || fmt.Sprint(st.Body["capacity"]) != "5" {
		t.Fatalf("the note says at least 5 and BAD_CAPACITY refuses only zero or below, so the accepted minimum is 5, not 1: %v", st)
	}
}

func TestABoundOnANumberIsNoMalformedRequestTheShapePassMisses(t *testing.T) {
	overlay := strings.Replace(flatSlotsOverlay, `        exports:
            slot_id: the slot opened`, `        failures:
            - reason: INVALID_ARGUMENT
              field: capacity
              when: capacity is less than 1 or more than 20
        exports:
            slot_id: the slot opened`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/OpenSlot", libraryFrom(t, overlay), catalogtest.Flat(), "x")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range p.GapNotes() {
		if strings.Contains(g, "names no field and value the plan can build") {
			t.Fatalf("the boundary probes send capacity 0 and 21 for this failure, so no gap may say nothing sends it: %s", g)
		}
	}
	if _, ok := p.Chain.Step("open_slot_capacity_above_max"); !ok {
		t.Fatal("the failure's bound is probed")
	}
}

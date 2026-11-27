package contract_test

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

const flatSlotsOverlay = `apiVersion: shrt/contract/v1
domain: schedule
rpcs:
    shrt.flat.v1.ScheduleService/CreateDoctor:
        summary: creates a doctor
        required: [full_name]
        fields:
            full_name:
                value: Dr ${vars.tag}
        exports:
            doctor_id: the doctor slots are opened for
        status: draft
    shrt.flat.v1.ScheduleService/OpenSlot:
        summary: opens a slot for a doctor
        required: [doctor_id, starts_at, capacity]
        fields:
            doctor_id:
                from: shrt.flat.v1.ScheduleService/CreateDoctor->doctor_id
            starts_at:
                value: ${nowunix+172800}
            capacity:
                value: "3"
                note: at least 1, at most 20
        exports:
            slot_id: the slot opened
        status: draft
    shrt.flat.v1.ScheduleService/ListSlots:
        summary: lists one doctor's slots, sorted by starts_at
        required: [doctor_id]
        needs: [shrt.flat.v1.ScheduleService/OpenSlot]
        fields:
            doctor_id:
                from: shrt.flat.v1.ScheduleService/CreateDoctor->doctor_id
                note: filter, only this doctor's slots are returned
        terminal:
            slots: the doctor's slots
        status: draft
    shrt.flat.v1.ScheduleService/Book:
        summary: books a slot
        required: [slot_id]
        fields:
            slot_id:
                from: shrt.flat.v1.ScheduleService/OpenSlot->slot_id
        exports:
            booking_id: the booking made
        status: draft
    shrt.flat.v1.ScheduleService/ListBookings:
        summary: lists the bookings of one doctor's slots
        required: [doctor_id]
        needs: [shrt.flat.v1.ScheduleService/Book]
        fields:
            doctor_id:
                from: shrt.flat.v1.ScheduleService/CreateDoctor->doctor_id
        status: draft
`

func TestPlanForAListWhoseProducerAnswersTheIDFlatAssertsItsFixtures(t *testing.T) {
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListSlots", libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "list")
	if err != nil {
		t.Fatal(err)
	}
	list, ok := p.Chain.Step("list_slots")
	if !ok {
		t.Fatalf("no list_slots step: %+v", p.Chain.Steps)
	}
	members, closed := []string{}, false
	for _, e := range list.Expect {
		if m, ok := e.Includes.(map[string]any); ok && e.Path == "slots" {
			members = append(members, fmt.Sprint(m["slot_id"]))
		}
		closed = closed || e.Path == "slots.3" && e.Exists != nil && !*e.Exists
	}
	want := []string{"${open_slot.slot_id}", "${open_slot_2.slot_id}", "${open_slot_3.slot_id}"}
	if !slices.Equal(members, want) || !closed {
		t.Fatalf("OpenSlot answers slot_id flat, so list_slots must hold exactly its fixtures by ${<step>.slot_id}, "+
			"or a backend ignoring the doctor_id filter passes: includes %v, closed at slots.3: %v\n%s", members, closed, strings.Join(p.Notes, "\n"))
	}
}

func TestPlanForAListDoesNotCopyAFlatProducerThatActsOnARecordTheListDoesNotName(t *testing.T) {
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListBookings", libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Chain.Steps {
		if st.Call == "shrt.flat.v1.ScheduleService/Book" && st.ID != "book" {
			t.Fatalf("Book answers booking_id flat but books open_slot, which ListBookings does not name, so a copy of it "+
				"would book the same slot again; got %s:\n%s", st.ID, strings.Join(p.Notes, "\n"))
		}
	}
}

func TestPlanForAListKeepsTheFixturesItVariesWithinTheirStatedMaximum(t *testing.T) {
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListSlots", libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "list")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, st := range p.Chain.Steps {
		if st.Call != "shrt.flat.v1.ScheduleService/OpenSlot" {
			continue
		}
		n, err := strconv.Atoi(fmt.Sprint(st.Body["capacity"]))
		if err != nil || n < 1 || n > 20 {
			t.Fatalf("%s opens a slot with capacity %v, outside the 1..20 its contract states, so the fixture is refused "+
				"before the list is ever read", st.ID, st.Body["capacity"])
		}
		seen[fmt.Sprint(n)] = true
	}
	if len(seen) < 3 {
		t.Fatalf("the fixtures must still differ in capacity, so an order by it is told apart from creation order: %v", seen)
	}
}

func TestPlanForAListDoesNotSayNothingCreatesItsItemsWhenAFlatWriteDoes(t *testing.T) {
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListSlots", libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range p.Notes {
		if strings.Contains(n, "nothing in this chain creates") {
			t.Fatalf("OpenSlot, which the list needs, answers slot_id, so the plan must not say nothing creates a slot: %s", n)
		}
	}
}

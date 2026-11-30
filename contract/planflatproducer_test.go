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
    shrt.flat.v1.ScheduleService/Confirm:
        summary: confirms a booking
        required: [booking_id]
        fields:
            booking_id:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        exports:
            confirmation_id: the confirmation made
        status: draft
    shrt.flat.v1.ScheduleService/ListConfirmations:
        summary: lists the confirmations of one doctor's bookings
        required: [doctor_id]
        needs: [shrt.flat.v1.ScheduleService/Confirm]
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
		if strings.HasPrefix(e.Path, "slots.") && strings.HasSuffix(e.Path, ".slot_id") && e.Equals != nil {
			members = append(members, fmt.Sprint(e.Equals))
		}
		closed = closed || e.Path == "slots.3" && e.Exists != nil && !*e.Exists
	}
	slices.Sort(members)
	want := []string{"${open_slot.slot_id}", "${open_slot_2.slot_id}", "${open_slot_3.slot_id}"}
	if !slices.Equal(members, want) || !closed {
		t.Fatalf("OpenSlot answers slot_id flat, so list_slots must hold exactly its fixtures by ${<step>.slot_id}, "+
			"or a backend ignoring the doctor_id filter passes: includes %v, closed at slots.3: %v\n%s", members, closed, strings.Join(p.Notes, "\n"))
	}
}

func TestPlanForAListGivesEachCopyOfAFlatProducerItsOwnRecordsTheListDoesNotName(t *testing.T) {
	for _, tc := range []struct{ rpc, list, path string }{
		{"ListBookings", "list_bookings", "bookings"},
		{"ListConfirmations", "list_confirmations", "confirmations"},
	} {
		p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/"+tc.rpc, libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "list")
		if err != nil {
			t.Fatal(err)
		}
		list, ok := p.Chain.Step(tc.list)
		if !ok {
			t.Fatalf("no %s step: %+v", tc.list, p.Chain.Steps)
		}
		members := 0
		for _, e := range list.Expect {
			if _, ok := e.Includes.(map[string]any); ok && e.Path == tc.path {
				members++
			}
		}
		slots := map[string]string{}
		pos := map[string]int{}
		for i, st := range p.Chain.Steps {
			pos[st.ID] = i
			if st.Call == "shrt.flat.v1.ScheduleService/Book" {
				slot := fmt.Sprint(st.Body["slot_id"])
				if other, taken := slots[slot]; taken {
					t.Fatalf("%s: %s and %s both book %s, so the second is refused as a double booking: each copy "+
						"needs its own OpenSlot", tc.rpc, other, st.ID, slot)
				}
				slots[slot] = st.ID
			}
		}
		for slot, book := range slots {
			src := strings.TrimSuffix(strings.TrimPrefix(slot, "${"), ".slot_id}")
			opened, ok := p.Chain.Step(src)
			if !ok || pos[src] > pos[book] || fmt.Sprint(opened.Body["doctor_id"]) != "${create_doctor.doctor_id}" {
				t.Fatalf("%s: %s books %s, which must be a slot of create_doctor opened before it", tc.rpc, book, slot)
			}
		}
		if members < 3 || len(slots) < 3 {
			t.Fatalf("%s: the producer answers its id flat, so %s can hold fixtures by id once each has its own "+
				"records; got %d includes over %d bookings:\n%s", tc.rpc, tc.list, members, len(slots), strings.Join(p.Notes, "\n"))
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

func TestPlanForAListNamesTheOtherParentByTheFilterNotByItsCreatingStep(t *testing.T) {
	overlay := strings.ReplaceAll(flatSlotsOverlay, "CreateDoctor", "AddDoctor")
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListSlots", libraryFrom(t, overlay), catalogtest.Flat(), "list")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Chain.Step("open_slot_other_doctor"); !ok {
		ids := []string{}
		for _, st := range p.Chain.Steps {
			ids = append(ids, st.ID)
		}
		t.Fatalf("ListSlots filters by doctor_id, so the slot of another doctor is open_slot_other_doctor, "+
			"whatever the rpc making the doctor is called: %v", ids)
	}
	for _, n := range p.Notes {
		if strings.Contains(n, "another add_doctor") {
			t.Fatalf("the note must say another doctor: %s", n)
		}
	}
}

func TestPlanForAListInTheOrderOfItsProducersActionAssertsCreationOrder(t *testing.T) {
	overlay := strings.Replace(flatSlotsOverlay, "summary: lists the bookings of one doctor's slots", "summary: lists the bookings of one doctor's slots in booking order", 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListBookings", libraryFrom(t, overlay), catalogtest.Flat(), "list")
	if err != nil {
		t.Fatal(err)
	}
	list, ok := p.Chain.Step("list_bookings")
	if !ok {
		t.Fatalf("no list_bookings step: %+v", p.Chain.Steps)
	}
	got := map[string]string{}
	for _, e := range list.Expect {
		got[e.Path] = fmt.Sprint(e.Equals)
	}
	for i, id := range []string{"book", "book_2", "book_3"} {
		path := fmt.Sprintf("bookings.%d.booking_id", i)
		if want := "${" + id + ".booking_id}"; got[path] != want {
			t.Fatalf("Book makes the bookings, so \"in booking order\" is the order they were made: %s must equal %s, got %q\n%s",
				path, want, got[path], strings.Join(p.Notes, "\n"))
		}
	}
}

func TestPlanForAListSortedByATimeSpreadsItsFixturesAndAssertsThemInThatOrder(t *testing.T) {
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListSlots", libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "list")
	if err != nil {
		t.Fatal(err)
	}
	starts := map[string]string{}
	for _, st := range p.Chain.Steps {
		if st.Call == "shrt.flat.v1.ScheduleService/OpenSlot" {
			starts["${"+st.ID+".slot_id}"] = fmt.Sprint(st.Body["starts_at"])
		}
	}
	list, _ := p.Chain.Step("list_slots")
	order := []string{}
	for _, e := range list.Expect {
		if strings.HasPrefix(e.Path, "slots.") && strings.HasSuffix(e.Path, ".slot_id") {
			order = append(order, starts[fmt.Sprint(e.Equals)])
		}
	}
	want := []string{"${nowunix+172800}", "${nowunix+176400}", "${nowunix+180000}"}
	if !slices.Equal(order, want) {
		t.Fatalf("the slots are sorted by starts_at, whose value is a clock reference, so the fixtures start an hour apart "+
			"and list_slots asserts them earliest first: %v\n%s", order, strings.Join(p.Notes, "\n"))
	}
	for _, st := range p.Chain.Steps {
		if strings.HasPrefix(st.ID, "open_slot_2_") {
			t.Fatalf("the list cap copies the earliest fixture in the chain, open_slot, not the one listed first: %s", st.ID)
		}
	}
}

func TestPlanForAListGivesEveryCapFixtureItsOwnTime(t *testing.T) {
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListSlots", libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "list")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	for _, st := range p.Chain.Steps {
		if st.Call != "shrt.flat.v1.ScheduleService/OpenSlot" || strings.Contains(st.ID, "other") {
			continue
		}
		at := fmt.Sprint(st.Body["starts_at"])
		if other, taken := seen[at]; taken {
			t.Fatalf("%s and %s open slots at %s, so a list sorted by starts_at holds them in whatever order they ran", other, st.ID, at)
		}
		seen[at] = st.ID
	}
	if len(seen) < 12 {
		t.Fatalf("the list cap brings the fixtures to 12: %v", seen)
	}
}

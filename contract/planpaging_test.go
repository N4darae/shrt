package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

const pagedSlots = `    shrt.flat.v1.ScheduleService/ListSlotsPaged:
        summary: lists one doctor's slots, sorted by starts_at, a page at a time
        required: [doctor_id]
        needs: [shrt.flat.v1.ScheduleService/OpenSlot]
        fields:
            doctor_id:
                from: shrt.flat.v1.ScheduleService/CreateDoctor->doctor_id
            page_size:
                value: "0"
                note: 0 means 50
            page_token:
                value: ""
        exports:
            next_page_token: set when more remain
        status: draft
`

func pagedPlan(t *testing.T, overlay string) *contract.Plan {
	t.Helper()
	chain.SetEnvelope("result.code", "SUCCESS")
	t.Cleanup(func() { chain.SetEnvelope("", "") })
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListSlotsPaged", libraryFrom(t, overlay), catalogtest.Flat(), "paged")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func expectAt(st *chain.Step, path string) (chain.Expectation, bool) {
	for _, e := range st.Expect {
		if e.Path == path {
			return e, true
		}
	}
	return chain.Expectation{}, false
}

func TestPlanWalksAPagedListOnePageShortOfItsFixtures(t *testing.T) {
	p := pagedPlan(t, flatSlotsOverlay+pagedSlots)
	list := planStep(t, p, "list_slots_paged")
	first := planStep(t, p, "list_slots_paged_page_1")
	second := planStep(t, p, "list_slots_paged_page_2")
	if fmt.Sprint(first.Body["page_size"]) != "2" || fmt.Sprint(second.Body["page_size"]) != "2" {
		t.Fatalf("three ordered fixtures are walked two at a time: %v / %v", first.Body, second.Body)
	}
	if second.Body["page_token"] != "${list_slots_paged_page_1.next_page_token}" {
		t.Fatalf("the second page follows the first page's token: %v", second.Body)
	}
	for i, st := range []*chain.Step{first, first, second} {
		path := fmt.Sprintf("slots.%d.slot_id", i)
		if st == second {
			path = "slots.0.slot_id"
		}
		want, _ := expectAt(list, fmt.Sprintf("slots.%d.slot_id", i))
		got, ok := expectAt(st, path)
		if !ok || got.Equals != want.Equals {
			t.Fatalf("%s holds the fixture the full list has at %d (%v), got %+v", st.ID, i, want.Equals, st.Expect)
		}
	}
	if e, ok := expectAt(first, "next_page_token"); !ok || !e.NotEmpty {
		t.Fatalf("the first page leaves one behind, so it answers a token: %+v", first.Expect)
	}
	if e, ok := expectAt(second, "slots.1"); !ok || e.Exists == nil || *e.Exists {
		t.Fatalf("the second page holds only the last fixture: %+v", second.Expect)
	}
	if e, ok := expectAt(second, "next_page_token"); !ok || e.Equals != "" {
		t.Fatalf("the token is set only when more remain, so the last page has none: %+v", second.Expect)
	}
	for _, g := range p.GapNotes() {
		if strings.Contains(g, "next_page_token") {
			t.Fatalf("the walk asserts the token both ways, so no gap names it: %s", g)
		}
	}
}

func TestPlanAssertsNoLastPageTokenTheContractDoesNotState(t *testing.T) {
	p := pagedPlan(t, flatSlotsOverlay+strings.Replace(pagedSlots, "next_page_token: set when more remain", "next_page_token: the next page", 1))
	if _, ok := expectAt(planStep(t, p, "list_slots_paged_page_2"), "next_page_token"); ok {
		t.Fatal("nothing says the last page answers no token")
	}
}

func TestPlanWalksNoPagesOfAListWithoutAPageToken(t *testing.T) {
	chain.SetEnvelope("result.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/ListSlots", libraryFrom(t, flatSlotsOverlay), catalogtest.Flat(), "flat")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Chain.Steps {
		if strings.Contains(st.ID, "_page_") {
			t.Fatalf("ListSlots takes no page token, got %s", st.ID)
		}
	}
}

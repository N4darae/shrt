package contract

import (
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
)

func TestAnOnRecordIsFoundThroughTheFieldLintChose(t *testing.T) {
	const open = "shrt.flat.v1.ScheduleService/OpenSlot"
	rebook := &chain.Step{ID: "rebook", Call: "shrt.flat.v1.ScheduleService/Hold", Body: map[string]any{
		"booking_id": "${book.booking_id}", "slot_id": "${open_slot_2.slot_id}"}}
	p := &Plan{cat: catalogtest.Flat(), Chain: &chain.Chain{Steps: []*chain.Step{
		{ID: "open_slot", Call: open, Body: map[string]any{}},
		{ID: "open_slot_2", Call: open, Body: map[string]any{}},
		{ID: "book", Call: "shrt.flat.v1.ScheduleService/Book", Body: map[string]any{"slot_id": "${open_slot.slot_id}"}},
		rebook,
	}}}
	if got := p.ancestorThrough(rebook, "booking_id", open); got != "open_slot" {
		t.Fatalf("lint chose booking_id, which reaches open_slot through book, so the level moves there, not on open_slot_2: %s", got)
	}
	if got := p.ancestorOf(rebook, open); got != "open_slot_2" {
		t.Fatalf("searching the whole body finds the nearer open_slot_2: %s", got)
	}
}

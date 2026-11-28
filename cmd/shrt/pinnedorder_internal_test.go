package main

import (
	"encoding/json"
	"testing"

	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/diff"
	"github.com/N4darae/shrt/runner"
)

func TestAPinnedListThatGrewIsAMembershipChangeNotAReorder(t *testing.T) {
	items := []any{}
	for _, id := range []string{"other-1", "other-2", "other-3", "mine-1", "mine-2", "mine-3", "pinned"} {
		items = append(items, map[string]any{"slot_id": id})
	}
	response, _ := json.Marshal(map[string]any{"slots": items})
	rec := &runner.Record{Chain: "slice", Steps: []*runner.StepRecord{{ID: "list", Status: runner.StatusFailed, Response: response, Expect: []chain.ExpectResult{
		{Path: "slots.0.slot_id", Rule: "equals", Want: "mine-1", Got: "other-1"},
		{Path: "slots.1.slot_id", Rule: "equals", Want: "mine-2", Got: "other-2"},
		{Path: "slots.2.slot_id", Rule: "equals", Want: "mine-3", Got: "other-3"},
		{Path: "slots.3", Rule: "exists", Want: false, Got: true},
	}}}}
	held := map[string]bool{"list slots.2.slot_id": true, "list slots.3": true}
	if !pinnedAttribution(nil, rec, held).reordered("list", "slots.0.slot_id") {
		t.Fatalf("with no run to compare, the pinned extra item is taken as unchanged and the moved ids as a reorder")
	}
	a := resizedSince(pinnedAttribution(nil, rec, held), []diff.Change{{Step: "list", Path: "slots", Kind: diff.KindLength, Want: 4, Got: 7}})
	if a.reordered("list", "slots.0.slot_id") {
		t.Fatalf("slots held 4 items in the run the pins were taken from and holds 7 now: the slots at 0 to 2 are other " +
			"items, not the same items in another order")
	}
	if a.resized("list", "slots.0.slot_id") == "" {
		t.Fatalf("a list holding items it should not is a membership change")
	}
}

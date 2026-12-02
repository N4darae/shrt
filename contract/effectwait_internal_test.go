package contract

import (
	"slices"
	"testing"

	"github.com/N4darae/shrt/chain"
)

func TestAWriteMovingTwoLevelsWaitsForAReadOfEach(t *testing.T) {
	md := &effectModel{}
	pay, next := &chain.Step{ID: "pay_invoice"}, &chain.Step{ID: "refund"}
	md.wait(pay, "register_patient")
	md.wait(pay, "complete_visit")
	md.wait(pay, "complete_visit")
	if md.pending != pay || !slices.Equal(md.waiting, []string{"register_patient", "complete_visit"}) {
		t.Fatalf("pay_invoice moves the patient's balance and the invoice's paid_cents, so both wait for a read: %v", md.waiting)
	}
	md.wait(next, "complete_visit")
	if md.pending != next || !slices.Equal(md.waiting, []string{"complete_visit"}) {
		t.Fatalf("a later write starts its own list: %v", md.waiting)
	}
}

package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func TestAFieldTakenSameAsAnotherCallStillGetsItsStateRefusals(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatStatesOverlay, `        summary: records that the patient came to a BOOKED booking
        required: [booking_id]
        fields:
            booking_id:
                from: shrt.flat.v1.ScheduleService/Book->booking_id`, `        summary: records that the patient came to a BOOKED booking
        required: [booking_id]
        fields:
            booking_id:
                same_as: shrt.flat.v1.ScheduleService/Confirm->booking_id`, 1)
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", libraryFrom(t, overlay), catalogtest.Flat(), "attend")
	if err != nil {
		t.Fatal(err)
	}
	attend, _ := p.Chain.Step("attend")
	if got := fmt.Sprint(attend.Body["booking_id"]); got != "${book.booking_id}" {
		t.Fatalf("attend sends the booking confirm sent, got %s", got)
	}
	if _, found := p.Chain.Step("attend_when_cancelled"); !found {
		ids := []string{}
		for _, st := range p.Chain.Steps {
			ids = append(ids, st.ID)
		}
		t.Fatalf("booking_id is the one Confirm sent, which Book made, so Attend on a cancelled booking is still probed: %v\n%s",
			ids, strings.Join(p.Notes, "\n"))
	}
}

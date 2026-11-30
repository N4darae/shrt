package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func heldOverlay() string {
	return strings.Replace(flatRestoreOverlay, `            capacity:
                value: "3"
                note: at least 1, at most 20`, `            capacity:
                value: "3"
                note: at least 1, at most 20
        effects:
            held: zero`, 1) + `    shrt.flat.v1.ScheduleService/Hold:
        summary: holds a number of places of a slot
        required: [slot_id, count]
        fields:
            slot_id:
                from: shrt.flat.v1.ScheduleService/OpenSlot->slot_id
            count:
                value: "2"
        effects:
            held: {increase: count}
        status: draft
`
}

func TestAnEffectOnARecordItsCreatorAnswersOnlyByIDIsReadBack(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	lib := libraryFrom(t, heldOverlay())
	for _, i := range contract.LintLibrary(lib, catalogtest.Flat()) {
		if i.Severity == contract.SeverityError && strings.Contains(i.Field, "held") {
			t.Fatalf("OpenSlot answers only slot_id, but GetSlot reads held back by it, so the effect can be stated: %s %s", i.Field, i.Message)
		}
	}
	p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Hold", lib, catalogtest.Flat(), "hold")
	if err != nil {
		t.Fatal(err)
	}
	found := ""
	for _, st := range p.Chain.Steps {
		for _, e := range st.Expect {
			if e.Path == "slot.held" {
				found += st.ID + "=" + fmt.Sprint(e.Equals) + " "
			}
		}
	}
	if !strings.Contains(found, "=2") {
		t.Fatalf("a slot opens holding 0 and Hold adds 2, so a read of the slot after it asserts held is 2: %q\n%s", found, strings.Join(p.Notes, "\n"))
	}
}

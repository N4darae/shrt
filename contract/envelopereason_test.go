package contract_test

import (
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

func TestARefusalProbePinsTheEnvelopeToTheReasonWhenNoCodeFieldCarriesIt(t *testing.T) {
	o, err := contract.LoadOverlayBytes("test.yaml", []byte(`apiVersion: shrt/contract/v1
domain: test
rpcs:
    shrt.test.v1.ThingService/Create:
        summary: Create a thing.
        fields:
            name:
                value: widget ${vars.tag}
                note: unique
        failures:
            - reason: ALREADY_EXISTS
              field: name
              when: name is already taken
`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := contract.BuildPlan("shrt.test.v1.ThingService/Create", contract.NewLibrary([]*contract.Overlay{o}), catalogtest.New(), "t")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Chain.Steps {
		for _, e := range st.Expect {
			if e.Path == "error.code" && e.Equals == "ALREADY_EXISTS" {
				return
			}
		}
	}
	t.Fatalf("the duplicate probe expects error.code ALREADY_EXISTS, not only a code other than OK: %v", p.Notes)
}

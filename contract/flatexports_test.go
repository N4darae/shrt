package contract_test

import (
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

func TestAPlannedWriteWithAFlatResponseAssertsTheIdAnotherRpcTakes(t *testing.T) {
	o, err := contract.LoadOverlayBytes("test.yaml", []byte(`apiVersion: shrt/contract/v1
domain: test
rpcs:
    shrt.test.v1.ThingService/Create:
        summary: Create a thing.
        fields:
            name:
                value: widget ${vars.tag}
        exports:
            id: the thing later calls fetch
    shrt.test.v1.ThingService/Fetch:
        summary: Fetch a thing.
        fields:
            id:
                from: shrt.test.v1.ThingService/Create->id
`))
	if err != nil {
		t.Fatal(err)
	}
	lib := contract.NewLibrary([]*contract.Overlay{o})
	for target, wantAsserted := range map[string]bool{"shrt.test.v1.ThingService/Fetch": true, "shrt.test.v1.ThingService/Create": true} {
		p, err := contract.BuildPlan(target, lib, catalogtest.New(), "t")
		if err != nil {
			t.Fatal(err)
		}
		create := p.Chain.Steps[0]
		if create.Call != "shrt.test.v1.ThingService/Create" {
			t.Fatalf("plan of %s starts with %s", target, create.Call)
		}
		asserted := false
		for _, e := range create.Expect {
			asserted = asserted || (e.Path == "id" && e.NotEmpty)
		}
		if asserted != wantAsserted {
			t.Errorf("plan of %s: create asserts id not empty = %v, want %v (Fetch takes it from: Create, so Create answers it): %+v", target, asserted, wantAsserted, create.Expect)
		}
	}
}

func TestAnInBandInvalidArgumentFailureGetsItsMalformedRequestProbe(t *testing.T) {
	o, err := contract.LoadOverlayBytes("test.yaml", []byte(`apiVersion: shrt/contract/v1
domain: test
rpcs:
    shrt.test.v1.ThingService/Create:
        summary: Create a thing.
        required: [name]
        fields:
            name:
                value: widget ${vars.tag}
        failures:
            - reason: INVALID_ARGUMENT
              field: name
              when: name is empty
`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := contract.BuildPlan("shrt.test.v1.ThingService/Create", contract.NewLibrary([]*contract.Overlay{o}), catalogtest.New(), "t")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Chain.Steps {
		if st.Body["name"] != "" {
			continue
		}
		for _, e := range st.Expect {
			if e.Equals == "INVALID_ARGUMENT" && e.Path != "transport.code" {
				return
			}
		}
		t.Fatalf("the empty-name probe expects the in-band refusal: %+v", st.Expect)
	}
	t.Fatalf("a reason: INVALID_ARGUMENT failure gets an empty-name probe: %v", p.Notes)
}

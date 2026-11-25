package contract_test

import (
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

func TestAPlannedWriteWithAFlatResponseAssertsTheIdItExports(t *testing.T) {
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
`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := contract.BuildPlan("shrt.test.v1.ThingService/Create", contract.NewLibrary([]*contract.Overlay{o}), catalogtest.New(), "t")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Chain.Steps {
		if st.Call == "shrt.test.v1.ThingService/Create" && !st.AllowFail && contract.AssertsOnlyVerdict(st) {
			t.Errorf("step %s asserts only the verdict, though Create exports id: %+v", st.ID, st.Expect)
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

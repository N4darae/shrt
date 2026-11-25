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

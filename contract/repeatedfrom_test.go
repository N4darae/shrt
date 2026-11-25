package contract_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

func TestAFromIntoARepeatedFieldSendsTheOneValueAsAList(t *testing.T) {
	o, err := contract.LoadOverlayBytes("test.yaml", []byte(`apiVersion: shrt/contract/v1
domain: test
rpcs:
    shrt.test.v1.ThingService/Create:
        summary: Create a thing.
        fields:
            name:
                value: widget ${vars.tag}
    shrt.test.v1.BatchService/Preview:
        summary: Preview a batch of things.
        fields:
            lines:
                from: shrt.test.v1.ThingService/Create->id
`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := contract.BuildPlan("shrt.test.v1.BatchService/Preview", contract.NewLibrary([]*contract.Overlay{o}), catalogtest.Batch(), "t")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Chain.Steps {
		if st.Call != "shrt.test.v1.BatchService/Preview" {
			continue
		}
		if list, ok := st.Body["lines"].([]any); !ok || len(list) != 1 {
			t.Fatalf("step %s: lines is repeated, so the one id goes in a list, got %#v", st.ID, st.Body["lines"])
		}
		return
	}
	t.Fatal("no Preview step planned")
}

func TestPerItemOnAListOfSingleValuesSaysWhyItIsRefused(t *testing.T) {
	o, err := contract.LoadOverlayBytes("test.yaml", []byte(`apiVersion: shrt/contract/v1
domain: test
rpcs:
    shrt.test.v1.BatchService/Preview:
        summary: Preview a batch of things.
        effects:
            lines: per_item
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range contract.LintAll(contract.NewLibrary([]*contract.Overlay{o}), catalogtest.Batch(), nil) {
		if strings.Contains(is.Message, "per_item") {
			if !strings.Contains(is.Message, `"lines" is a list of single values`) {
				t.Fatalf("the refusal says what is wrong with lines: %s", is.Message)
			}
			return
		}
	}
	t.Fatal("per_item on a list of single values is refused")
}

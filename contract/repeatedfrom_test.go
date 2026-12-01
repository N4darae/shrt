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

func TestPerItemOnAListOfIDsIsAccepted(t *testing.T) {
	o, err := contract.LoadOverlayBytes("test.yaml", []byte(`apiVersion: shrt/contract/v1
domain: test
rpcs:
    shrt.test.v1.BatchService/Preview:
        summary: Preview a batch of things.
        effects:
            lines: per_item
            amount: per_item
`))
	if err != nil {
		t.Fatal(err)
	}
	refused := []string{}
	for _, is := range contract.LintAll(contract.NewLibrary([]*contract.Overlay{o}), catalogtest.Batch(), nil) {
		if strings.Contains(is.Message, "per_item") {
			refused = append(refused, is.Message)
		}
	}
	if len(refused) != 1 || !strings.Contains(refused[0], `"amount" is not a field`) {
		t.Fatalf("per_item on lines, a list of ids, is accepted, and only amount, which the request lacks, is refused: %q", refused)
	}
}

func TestAWordInAFailuresCodeSaysToUseReason(t *testing.T) {
	_, err := contract.LoadOverlayBytes("t.yaml", []byte("apiVersion: shrt/contract/v1\ndomain: d\nrpcs:\n    a.v1.S/M:\n        summary: s\n        failures:\n            - code: NOT_FOUND\n              when: x\n"))
	if err == nil || !strings.Contains(err.Error(), "a code that is a word, such as NOT_FOUND, goes in reason:") {
		t.Fatalf("code: takes a number, so a word there is refused with where it goes: %v", err)
	}
}

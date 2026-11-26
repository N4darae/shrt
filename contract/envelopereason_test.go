package contract_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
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

func TestAPlanSaysWhichDeclaredFailuresNoStepChecks(t *testing.T) {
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
            - reason: STORE_FULL
              when: the store already holds a hundred things
`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := contract.BuildPlan("shrt.test.v1.ThingService/Create", contract.NewLibrary([]*contract.Overlay{o}), catalogtest.New(), "t")
	if err != nil {
		t.Fatal(err)
	}
	notes := strings.Join(p.Notes, "\n")
	if !strings.Contains(notes, "no planned step expects STORE_FULL") || strings.Contains(notes, "no planned step expects INVALID_ARGUMENT") || strings.Contains(notes, "STORE_FULL, INVALID_ARGUMENT") {
		t.Fatalf("the gap names STORE_FULL, which no step reaches, and not INVALID_ARGUMENT, which a probe checks:\n%s", notes)
	}
}

func TestAStatedMaximumGetsAProbeAtItAndOneAbove(t *testing.T) {
	o, err := contract.LoadOverlayBytes("shop.yaml", []byte(`apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    shop.catalog.v1.ProductService/CreateProduct:
        summary: Create a product.
        fields:
            sku:
                value: sku-${vars.tag}
            price_minor:
                value: "100"
                note: at least 1, at most 500
`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := contract.BuildPlan("shop.catalog.v1.ProductService/CreateProduct", contract.NewLibrary([]*contract.Overlay{o}), catalogtest.Shop(), "t")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	for _, st := range p.Chain.Steps {
		got[st.ID] = st.Body["price_minor"]
	}
	if got["create_product_price_minor_max"] != "500" || got["create_product_price_minor_above_max"] != "501" {
		t.Fatalf("want probes at 500 and 501, got %v", got)
	}
}

func TestFailureGapsNameEachDeclaredFailureNoChainExpects(t *testing.T) {
	o, err := contract.LoadOverlayBytes("test.yaml", []byte(`apiVersion: shrt/contract/v1
domain: test
rpcs:
    shrt.test.v1.ThingService/Create:
        summary: Create a thing.
        failures:
            - reason: STORE_FULL
              when: the store already holds a hundred things
            - reason: NAME_TAKEN
              when: the name is taken
            - reason: FROZEN
              unreachable: the store is never frozen in a test
`))
	if err != nil {
		t.Fatal(err)
	}
	chains := []*chain.Chain{{Name: "c", Steps: []*chain.Step{{ID: "dup", Call: "shrt.test.v1.ThingService/Create",
		Expect: []chain.Expectation{{Path: "error.code", Equals: "NAME_TAKEN"}}}}}}
	gaps := contract.FailureGaps(chains, contract.NewLibrary([]*contract.Overlay{o}), catalogtest.New(), nil)
	if len(gaps) != 1 || gaps[0].Failure != "STORE_FULL" {
		t.Fatalf("only STORE_FULL is declared, reachable and expected by no chain: %+v", gaps)
	}
}

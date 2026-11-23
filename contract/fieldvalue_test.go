package contract_test

import (
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func richOrderWith(t *testing.T, field string) *contract.Library {
	t.Helper()
	return shopLibrary(t, `apiVersion: shrt/contract/v1
domain: orders
rpcs:
    shrt.test.rich.v1.OrderService/PlaceOrder:
        summary: places an order
        required: [NONE]
        fields:
            `+field+`
        status: draft
`)
}

func TestPlanSetsABoolValueFieldFromItsValue(t *testing.T) {
	cat := catalogtest.Rich()
	p, err := contract.BuildPlan("shrt.test.rich.v1.OrderService/PlaceOrder", richOrderWith(t, `flagged: {value: "true"}`), cat, "p")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := planStep(t, p, "place_order").Body["flagged"].(bool); !got {
		t.Fatalf("flagged is sent as the bool true, got %#v", planStep(t, p, "place_order").Body["flagged"])
	}
	for _, i := range chain.Lint(p.Chain, cat) {
		if i.Severity == chain.SeverityError && i.Step == "place_order" {
			t.Errorf("chain lint error: [%s] %s", i.Step, i.Message)
		}
	}
}

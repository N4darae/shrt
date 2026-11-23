package contract_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

func TestBoundaryNoteAsksForAMinimumOnlyForAFieldItDidNotProbe(t *testing.T) {
	p, text, notes := shopDemoPlan(t, "AddStock")
	planStep(t, p, "add_stock_qty_min")
	planStep(t, p, "add_stock_qty_below_min")
	for _, line := range strings.Split(notes, "\n") {
		if strings.Contains(line, "boundary and magnitude probes") && strings.Contains(line, "declare a minimum") {
			t.Fatalf("qty was probed at its minimum, so the note must not ask for one:\n%s\n%s", line, text)
		}
	}
}

func TestPlanReadsAFieldNoteAsTheValuesItAccepts(t *testing.T) {
	for note, want := range map[string]string{
		"must be less than 100":     "",
		"must not be less than 100": "100",
		"no less than 100":          "100",
		"must be greater than 100":  "101",
		"must be over 100":          "101",
		"no more than 100":          "",
	} {
		p := planWithEnvelope(t, shopCreateProduct, catalogtest.Shop(), `apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    shop.catalog.v1.ProductService/CreateProduct:
        summary: adds a product
        required: [sku]
        fields:
            sku: {value: SKU-1}
            price_minor: {value: "50", note: `+note+`}
        status: draft
`)
		st, ok := p.Chain.Step("create_product_price_minor_min")
		switch {
		case want == "" && ok:
			t.Errorf("note %q states no minimum, but %s sends %s", note, st.ID, bodyAt(t, st, "price_minor"))
		case want != "" && !ok:
			t.Errorf("note %q states a minimum of %s, but no step probes it", note, want)
		case ok && bodyAt(t, st, "price_minor") != want:
			t.Errorf("note %q: the minimum probed is %s, want %s", note, bodyAt(t, st, "price_minor"), want)
		}
		if _, ok := p.Chain.Step("create_product_price_minor_large"); ok && want == "" {
			t.Errorf("note %q caps price_minor at 100 or below, but 12345 is sent expecting success", note)
		}
	}
	p, _ := shopDemoMutated(t, contract.PlanOptions{}, func(rpcs map[string]*contract.RPCContract) {
		if c := rpcs[shopCreateProduct]; c != nil {
			c.Fields["price_minor"].Note = "price in cents, must be greater than 100"
		}
	}, "CreateOrder")
	if got := bodyAt(t, planStep(t, p, "create_product_for_create_order_wide_total"), "price_minor"); got == "100" {
		t.Errorf("a note that asks for more than 100 does not cap the wide-total price at 100")
	}
}

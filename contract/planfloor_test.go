package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func TestPlanAssertsANumberTheContractSaysIsNeverNegative(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	overlay := strings.Replace(factsOverlay, `        summary: Adds stock.`, `        summary: Moves stock; the level is never negative.`, 1)
	p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, overlay), catalogtest.Shop(), "p")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := p.Chain.Step("add_stock")
	for _, e := range st.Expect {
		if e.Path == "qty_on_hand" && fmt.Sprint(e.Gte) == "0" {
			return
		}
	}
	t.Fatalf("AddStock declares qty_on_hand and says the level is never negative, so the plan asserts qty_on_hand >= 0: %+v", st.Expect)
}

func TestPlanAssertsNoFloorTheContractDoesNotState(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, factsOverlay), catalogtest.Shop(), "p")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := p.Chain.Step("add_stock")
	for _, e := range st.Expect {
		if e.Gte != nil && fmt.Sprint(e.Gte) == "0" {
			t.Fatalf("nothing says qty_on_hand is never negative: %+v", e)
		}
	}
}

func TestAnEffectOnANumberTheRpcAnswersButNoWiredRecordHoldsSaysWhy(t *testing.T) {
	overlay := strings.Replace(factsOverlay, `            id_product:
                from: shop.catalog.v1.ProductService/CreateProduct->product.id_product
            qty:`, `            qty:`, 1)
	overlay = strings.Replace(overlay, `        terminal:
            qty_on_hand: the level after the add`, `        effects:
            qty_on_hand: {increase: qty}
        terminal:
            qty_on_hand: the level after the add`, 1)
	for _, is := range contract.LintAll(shopLibrary(t, overlay), catalogtest.Shop(), nil) {
		if strings.Contains(is.Field, "effects.qty_on_hand") {
			if !strings.Contains(is.Message, "AddStock answers qty_on_hand, but no request field is wired with from:") {
				t.Fatalf("AddStock answers qty_on_hand itself, so the refusal says what is missing: %s", is.Message)
			}
			return
		}
	}
	t.Fatal("an increase on a record no request field names is refused")
}

const aliasFactsOverlay = `        aliases:
            restock:
                note: a restock always leaves some on hand
                fields:
                    qty:
                        value: "7"
                terminal:
                    qty_on_hand: more than 0 after a restock
`

func TestPlanAssertsWhatAnAliasSaysOfItsOwnStep(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	overlay := strings.Replace(factsOverlay, `        terminal:
            qty_on_hand: the level after the add`, aliasFactsOverlay+`        terminal:
            qty_on_hand: the level after the add`, 1)
	p, err := contract.BuildPlan(shopAddStock+"@restock", shopLibrary(t, overlay), catalogtest.Shop(), "p")
	if err != nil {
		t.Fatal(err)
	}
	gt := map[string]bool{}
	for _, st := range p.Chain.Steps {
		for _, e := range st.Expect {
			if e.Path == "qty_on_hand" && fmt.Sprint(e.Gt) == "0" {
				gt[st.ID] = true
			}
		}
	}
	if !gt["add_stock_restock"] || len(gt) != 1 {
		ids := []string{}
		for _, st := range p.Chain.Steps {
			ids = append(ids, st.ID)
		}
		t.Fatalf("@restock says qty_on_hand is more than 0, so its step alone asserts qty_on_hand > 0: %v of %v", gt, ids)
	}
}

func TestContractLintRefusesAnAliasFactTheResponseLacks(t *testing.T) {
	overlay := strings.Replace(factsOverlay, `        terminal:
            qty_on_hand: the level after the add`, strings.Replace(aliasFactsOverlay, "qty_on_hand: more", "qty_on_hnd: more", 1)+`        terminal:
            qty_on_hand: the level after the add`, 1)
	for _, is := range contract.LintAll(shopLibrary(t, overlay), catalogtest.Shop(), nil) {
		if strings.Contains(is.Message, `@restock: terminal names "qty_on_hnd"`) {
			return
		}
	}
	t.Fatal("an alias fact naming no response field is an error")
}

func TestPlanAssertsANumberTheContractSaysIsMoreThanZero(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	overlay := strings.Replace(factsOverlay, `qty_on_hand: the level after the add`, `qty_on_hand: the level after the add, more than 0`, 1)
	p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, overlay), catalogtest.Shop(), "p")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := p.Chain.Step("add_stock")
	for _, e := range st.Expect {
		if e.Path == "qty_on_hand" && fmt.Sprint(e.Gt) == "0" {
			return
		}
	}
	t.Fatalf("AddStock says qty_on_hand is more than 0 after the add, so the plan asserts qty_on_hand > 0: %+v", st.Expect)
}

func TestPlanPointsAConditionalFactNothingAssertsAtAnAlias(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	overlay := strings.Replace(factsOverlay, `        summary: Adds stock.`, `        summary: Stocks a product.`, 1)
	overlay = strings.Replace(overlay, `qty_on_hand: the level after the add`, `qty_on_hand: 0 when the product is retired, else the level after`, 1)
	p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, overlay), catalogtest.Shop(), "p")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range p.Notes {
		if strings.Contains(n, "qty_on_hand (0 when the product is retired, else the level after) holds only in some cases") &&
			strings.Contains(n, "aliases.<name>.terminal") {
			return
		}
	}
	t.Fatalf("qty_on_hand holds only when the product is retired, and nothing asserts it, so a gap points at an alias:\n%s", strings.Join(p.Notes, "\n"))
}

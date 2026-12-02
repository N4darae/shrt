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

func TestAnAliasPlannedBesideItsPlainRpcGetsNoProbesOfItsOwn(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	overlay := strings.Replace(factsOverlay, `        terminal:
            qty_on_hand: the level after the add`, aliasFactsOverlay+`        failures:
            - reason: NOT_FOUND
              field: id_product
              when: no product has this id
        terminal:
            qty_on_hand: the level after the add`, 1)
	lib := shopLibrary(t, overlay)
	c, _ := lib.Get(shopAddStock)
	if got := contract.StatedAliases(c); len(got) != 1 || got[0] != "restock" {
		t.Fatalf("restock states what its step answers, so plan -all plans it: %v", got)
	}
	p, err := contract.BuildPlanWith([]string{shopAddStock, shopAddStock + "@restock"}, lib, catalogtest.Shop(), "p", contract.PlanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	plain, variant := 0, 0
	for _, st := range p.Chain.Steps {
		switch {
		case strings.HasPrefix(st.ID, "add_stock_restock_") && !strings.Contains(st.ID, "_for_"):
			variant++
		case strings.HasPrefix(st.ID, "add_stock_") && st.ID != "add_stock_restock":
			plain++
		}
	}
	if plain == 0 || variant > 0 {
		ids := []string{}
		for _, st := range p.Chain.Steps {
			ids = append(ids, st.ID)
		}
		t.Fatalf("add_stock is probed once; add_stock_restock only runs and asserts what @restock states (%d plain probes, %d restock probes): %v", plain, variant, ids)
	}
	if _, ok := p.Chain.Step("add_stock_restock"); !ok {
		t.Fatal("the alias step itself is planned")
	}
}

func TestPlanAssertsTheValueAFactSaysItEquals(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	for _, c := range []struct {
		text string
		want any
	}{
		{"equals 5, the first add on a new product", "5"},
		{"equals 5 when the product is new", nil},
		{"the level after the add", nil},
	} {
		overlay := strings.Replace(factsOverlay, `qty_on_hand: the level after the add`, `qty_on_hand: `+c.text, 1)
		p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, overlay), catalogtest.Shop(), "p")
		if err != nil {
			t.Fatal(err)
		}
		st, _ := p.Chain.Step("add_stock")
		var got any
		for _, e := range st.Expect {
			if e.Path == "qty_on_hand" && e.Equals != nil {
				got = fmt.Sprint(e.Equals)
			}
		}
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Fatalf("%q: want qty_on_hand equals %v, got %v: %+v", c.text, c.want, got, st.Expect)
		}
	}
}

func TestAStatedEqualTakesOnlyANumberTheEmptyStringOrACode(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	for text, want := range map[string]string{
		"equals the id of the visit recorded": "",
		"equals what the request sent":        "",
		"equals amount_cents":                 "",
		"equals VISIT_DONE, set by the desk":  "VISIT_DONE",
		"equals the empty string":             "<empty>",
	} {
		overlay := strings.Replace(flatStatesOverlay, "visit_id: the visit recorded", "visit_id: "+text, 1)
		p, err := contract.BuildPlan("shrt.flat.v1.ScheduleService/Attend", libraryFrom(t, overlay), catalogtest.Flat(), "attend")
		if err != nil {
			t.Fatal(err)
		}
		st, _ := p.Chain.Step("attend")
		got := ""
		for _, e := range st.Expect {
			if e.Path == "visit_id" && e.Equals != nil {
				if got = fmt.Sprint(e.Equals); got == "" {
					got = "<empty>"
				}
			}
		}
		if got != want {
			t.Errorf("%q: want visit_id equals %q, got %q", text, want, got)
		}
	}
}

func TestAStatedEqualHoldsOnlyOnTheStepThatSendsTheContractsValues(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	overlay := strings.Replace(factsOverlay, `qty_on_hand: the level after the add`, `qty_on_hand: equals 5, the first add on a new product`, 1)
	overlay = strings.Replace(overlay, `        terminal:`, `        failures:
            - reason: QTY_TOO_LOW
              field: qty
              when: qty is less than 1
        terminal:`, 1)
	p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, overlay), catalogtest.Shop(), "p")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Chain.Steps {
		for _, e := range st.Expect {
			if e.Path == "qty_on_hand" && fmt.Sprint(e.Equals) == "5" && st.ID != "add_stock" {
				t.Fatalf("%s sends qty %v, not the contract's 5, so it cannot be held to equals 5", st.ID, st.Body["qty"])
			}
		}
	}
}

func TestANegatedPositiveIsNoFloor(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	for text, want := range map[string]bool{
		"the level after the add, positive":        true,
		"the change, non-positive for a return":    false,
		"nonzero; negative for a refund":           false,
		"not positive once the shelf is emptied":   false,
		"never more than 0 after a full write-off": false,
	} {
		overlay := strings.Replace(factsOverlay, `qty_on_hand: the level after the add`, `qty_on_hand: `+text, 1)
		p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, overlay), catalogtest.Shop(), "p")
		if err != nil {
			t.Fatal(err)
		}
		st, _ := p.Chain.Step("add_stock")
		got := false
		for _, e := range st.Expect {
			got = got || e.Path == "qty_on_hand" && fmt.Sprint(e.Gt) == "0"
		}
		if got != want {
			t.Errorf("%q: gt 0 asserted %v, want %v", text, got, want)
		}
	}
}

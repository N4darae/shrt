package contract_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func TestAShortageProbeDoesNotTakeTheTargetsOwnQuantityForStockTheChainAdded(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	overlay := strings.Replace(factsOverlay, `        terminal:
            qty_on_hand: the level after the add`, `        effects:
            qty_on_hand: {increase: qty}
        failures:
            - reason: OVER_LIMIT
              field: qty
              when: qty_on_hand plus qty would exceed the shelf limit
        terminal:
            qty_on_hand: the level after the add`, 1)
	p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, overlay), catalogtest.Shop(), "p")
	if err != nil {
		t.Fatal(err)
	}
	probe, found := p.Chain.Step("add_stock_over_limit")
	if !found {
		t.Fatalf("no shortage probe:\n%s", strings.Join(p.Notes, "\n"))
	}
	if got := fmt.Sprint(probe.Body["qty"]); got == "6" {
		t.Fatalf("add_stock's own 5 is no stock the chain added before it, so the probe cannot ask for one more than it: %v", probe.Body)
	}
	if _, exact := p.Chain.Step("add_stock_exact_stock"); exact {
		t.Fatal("nothing else put a known quantity on hand, so no probe can ask for exactly it")
	}
}

func TestNoLargeQuantityIsExpectedToSucceedWhereAShortageRefusesIt(t *testing.T) {
	chain.SetEnvelope("status.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	effects := `        effects:
            qty_on_hand: {increase: qty}
`
	limit := `        failures:
            - reason: OVER_LIMIT
              field: qty
              when: qty_on_hand plus qty would exceed the shelf limit
`
	large := func(overlay string) []string {
		p, err := contract.BuildPlan(shopAddStock, shopLibrary(t, overlay), catalogtest.Shop(), "p")
		if err != nil {
			t.Fatal(err)
		}
		out := []string{}
		for _, st := range p.Chain.Steps {
			if strings.Contains(st.ID, "_large_") {
				out = append(out, st.ID)
			}
		}
		return out
	}
	at := `        terminal:
            qty_on_hand: the level after the add`
	if got := large(strings.Replace(factsOverlay, at, effects+at, 1)); len(got) == 0 {
		t.Fatal("with no limit stated, a large add is expected to succeed")
	}
	if got := large(strings.Replace(factsOverlay, at, effects+limit+at, 1)); len(got) > 0 {
		t.Fatalf("OVER_LIMIT refuses an add past the shelf limit, so no large add may expect success: %v", got)
	}
}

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

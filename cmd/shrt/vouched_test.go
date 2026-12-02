package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
	"github.com/N4darae/shrt/runner"
)

func vouchedRecord(checked string) *runner.Record {
	read := shopStep("get_after_add", shopGet, `{"product":{"id_product":"p1","sku":"A","qty_on_hand":"10"}}`, "create").with(func(st *runner.StepRecord) {
		st.Expect = append(st.Expect, chain.ExpectResult{Path: checked, Rule: "equals", Passed: true})
	})
	rec := shopRecord(
		shopStep("create", shopCreate, `{"product":{"id_product":"p1"}}`),
		shopStep("add_stock", shopAdd, `{"qty_on_hand":"10"}`, "create"),
		read,
		shopStep("list", shopList, `{"products":[{"id_product":"p1","price_minor":"0"}]}`, "create").failing("products.0.price_minor", "100", "0"),
	)
	for _, st := range rec.Steps {
		st.Request = json.RawMessage(`{"n":1}`)
	}
	rec.Status = runner.StatusFailed
	return rec
}

func vouchEnv(t *testing.T, effects string) *env {
	t.Helper()
	o, err := contract.LoadOverlayBytes("catalog.yaml", []byte(`apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    shop.catalog.v1.StockService/AddStock:
        summary: Adds stock.
        effects:
            `+effects+`
        status: draft
`))
	if err != nil {
		t.Fatal(err)
	}
	return &env{cat: catalogtest.Shop(), lib: contract.NewLibrary([]*contract.Overlay{o}), libOK: true}
}

func TestAReadAfterTheWriteThatReadItBackAsExpectedMakesTheSuspectUnclear(t *testing.T) {
	e := vouchEnv(t, "qty_on_hand: {increase: qty}\n            price_minor: zero")
	lines := failureRequests(e, vouchedRecord("product.qty_on_hand"), false)
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "unclear: write add_stock (StockService/AddStock) or the read ListProducts: "+
		"get_after_add read what add_stock wrote back as expected") {
		t.Fatalf("get_after_add read back the qty_on_hand add_stock answered, so list failing may be the read's own fault: %q", lines)
	}
	lines = failureRequests(e, vouchedRecord("product.sku"), false)
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "suspect write add_stock (") {
		t.Fatalf("get_after_add checked only sku, which add_stock does not move, so add_stock stays the suspect: %q", lines)
	}
	lines = failureRequests(vouchEnv(t, "qty_on_hand: none\n            price_minor: zero"), vouchedRecord("product.qty_on_hand"), false)
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "suspect write add_stock (") {
		t.Fatalf("add_stock's contract says it moves no qty_on_hand, so a read of it vouches for nothing: %q", lines)
	}
	lines = failureRequests(nil, vouchedRecord("product.qty_on_hand"), false)
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "suspect write add_stock (") {
		t.Fatalf("with no contract nothing says what add_stock moves, so it stays the suspect: %q", lines)
	}
}

func TestAGateRowSaysWhichReadVouchedForTheWrite(t *testing.T) {
	r := reason{Kind: reasonUnclear, Step: "pay", RPC: "x.v1.S/Pay", Read: "balance", ReadRPC: "x.v1.S/GetBalance", Vouch: "get_invoice"}
	if got := r.inRow(nil); !strings.HasSuffix(got, "or the read (GetBalance), though get_invoice read back what pay wrote") {
		t.Fatalf("got %q", got)
	}
}

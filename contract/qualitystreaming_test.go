package contract_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

func TestQualityDoesNotChargeAStreamingRPCShrtCannotCall(t *testing.T) {
	cat := catalogtest.Shop()
	watch := ""
	for _, m := range cat.Methods() {
		if m.Streaming() {
			watch = m.FullName
		}
	}
	if watch == "" {
		t.Fatal("the shop fixture carries a streaming rpc")
	}
	lib := contract.NewLibrary([]*contract.Overlay{{
		APIVersion: "shrt/contract/v1",
		Domain:     "orders",
		RPCs:       map[string]*contract.RPCContract{watch: {}},
	}})
	report := contract.Measure(lib, cat, "")
	for _, r := range report.RPCs {
		if strings.EqualFold(r.RPC, watch) {
			t.Fatalf("%s is out of scope for a unary-only tool, so it is not a gap, got %+v", watch, r)
		}
	}
	without := contract.Measure(contract.NewLibrary(nil), cat, "")
	if report.TotalScore != without.TotalScore {
		t.Fatalf("an entry for %s moved the score from %d to %d; a streaming rpc is not measured", watch, without.TotalScore, report.TotalScore)
	}
}

func TestPlanOfAServerStreamingRPCSaysInOneGapLineThatOnlyItsFirstMessageIsRead(t *testing.T) {
	cat := catalogtest.Shop()
	watch := ""
	for _, m := range cat.Methods() {
		if m.ServerStreaming && m.StreamRefusal() == "" {
			watch = m.FullName
		}
	}
	p, err := contract.BuildPlanWith([]string{watch}, contract.NewLibrary(nil), cat, "watch", contract.PlanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := watch + ": server-streaming; only its first message is read, so what it sends later (updates on change) is not checked"
	gaps := p.GapNotes()
	if len(gaps) == 0 || !slices.Contains(gaps, want) {
		t.Fatalf("want the gap %q, got %v", want, gaps)
	}
	unary, err := contract.BuildPlanWith([]string{"shop.orders.v1.OrderService/FetchOrder"}, contract.NewLibrary(nil), cat, "fetch", contract.PlanOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range unary.Notes {
		if strings.Contains(n, "server-streaming") {
			t.Fatalf("a unary rpc carries no streaming gap: %q", n)
		}
	}
}

func TestQualityCountsAFieldCheckedWhenAnyAliasSaysSo(t *testing.T) {
	o, err := contract.LoadOverlayBytes("orders.yaml", []byte(`apiVersion: shrt/contract/v1
domain: orders
rpcs:
    shop.orders.v1.OrderService/CreateOrder:
        summary: places an order
    shop.orders.v1.OrderService/CancelOrder:
        summary: cancels an order
        aliases:
            a:
                fields:
                    id_order:
                        from: shop.orders.v1.OrderService/CreateOrder->order.id_order
            b:
                fields:
                    id_order:
                        from: shop.orders.v1.OrderService/CreateOrder->order.id_order
                        checked_by: app_lookup
`))
	if err != nil {
		t.Fatal(err)
	}
	lib := contract.NewLibrary([]*contract.Overlay{o})
	for range 50 {
		for _, row := range contract.Measure(lib, catalogtest.Shop(), "orders").RPCs {
			if row.RPC == "shop.orders.v1.OrderService/CancelOrder" && len(row.UncheckedIDs) > 0 {
				t.Fatalf("alias b says how id_order is checked, so it is not unchecked: %v", row.UncheckedIDs)
			}
		}
	}
}

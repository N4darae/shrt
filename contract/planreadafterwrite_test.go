package contract_test

import (
	"testing"

	"github.com/N4darae/shrt/contract"
)

func readsAround(t *testing.T, p *contract.Plan, text, write string, before, after []string) {
	t.Helper()
	at := stepIndex(p.Chain, write)
	if at < 0 {
		t.Fatalf("no step %s:\n%s", write, text)
	}
	for i, id := range before {
		if got := stepIndex(p.Chain, id); got != at-len(before)+i {
			t.Fatalf("%s sits right before %s, got index %d of %d:\n%s", id, write, got, at, text)
		}
	}
	for i, id := range after {
		if got := stepIndex(p.Chain, id); got != at+1+i {
			t.Fatalf("%s sits right after %s, got index %d of %d:\n%s", id, write, got, at, text)
		}
	}
}

func TestPlanForAnIncreasingWriteReadsTheRecordBeforeAndAfterIt(t *testing.T) {
	p, text, _ := shopDemoPlan(t, "AddStock")
	readsAround(t, p, text, "add_stock", []string{"get_product_before_add_stock"}, []string{"get_product_after_add_stock"})
	if got := bodyAt(t, planStep(t, p, "get_product_before_add_stock"), "id_product"); got != "${create_product.product.id_product}" {
		t.Fatalf("the read before add_stock reads the product it stocks, got %s:\n%s", got, text)
	}
	wantExpect(t, planStep(t, p, "get_product_after_add_stock"), "product.qty_on_hand", 5)
	if stepIndex(p.Chain, "get_product_before_add_stock_qty_min") >= 0 || stepIndex(p.Chain, "get_product_after_add_stock_qty_min") >= 0 {
		t.Fatalf("only the target write gets the reads, not the boundary probes:\n%s", text)
	}
}

func TestPlanReadsBeforeAWriteWhoseReadAfterIsWrittenByHand(t *testing.T) {
	p, text, _ := shopDemoPlan(t, "AddStock", "GetProduct@after")
	readsAround(t, p, text, "add_stock", []string{"get_product_before_add_stock"}, []string{"get_product_after"})
	if stepIndex(p.Chain, "get_product_after_add_stock") >= 0 {
		t.Fatalf("the hand-written read after add_stock is kept as the only one:\n%s", text)
	}
}

func TestPlanAddsNoReadBeforeAWriteThatAReadAlreadyPrecedes(t *testing.T) {
	p, text, _ := shopDemoPlan(t, "GetProduct", "AddStock")
	readsAround(t, p, text, "add_stock", []string{"get_product"}, []string{"get_product_after_add_stock"})
	if stepIndex(p.Chain, "get_product_before_add_stock") >= 0 {
		t.Fatalf("get_product already reads the product right before add_stock:\n%s", text)
	}
	q, text, _ := shopDemoPlan(t, "GetProduct@before", "AddStock", "GetProduct@after")
	readsAround(t, q, text, "add_stock", []string{"get_product_before"}, []string{"get_product_after"})
}

func TestPlanReadsEveryRecordBeforeAndAfterABatchOrAReservingWrite(t *testing.T) {
	p, text, _ := shopDemoPlan(t, "AddStockBatch")
	readsAround(t, p, text, "add_stock_batch",
		[]string{"get_product_before_add_stock_batch", "get_product_2_before_add_stock_batch"},
		[]string{"get_product_after_add_stock_batch", "get_product_2_after_add_stock_batch"})
	q, text, _ := shopDemoPlan(t, "ConfirmOrder")
	readsAround(t, q, text, "confirm_order",
		[]string{"get_product_before_confirm_order", "get_product_2_before_confirm_order"},
		[]string{"get_product_after_confirm_order", "get_product_2_after_confirm_order"})
}

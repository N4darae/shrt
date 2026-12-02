package contract

import (
	"os"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
)

func FuzzPlanningFromAContractNeverPanics(f *testing.F) {
	for _, path := range []string{"testdata/shopdemo/contracts/orders.yaml", "testdata/shopdemo/contracts/catalog.yaml"} {
		if raw, err := os.ReadFile(path); err == nil {
			f.Add(raw)
		}
	}
	f.Add([]byte(`apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    shop.catalog.v1.ProductService/CreateProduct:
        summary: Adds a product.
        fields:
            sku:
                value: SKU-1
        effects:
            qty_on_hand: zero
        status: draft
    shop.catalog.v1.StockService/AddStock:
        summary: Adds stock.
        fields:
            id_product:
                from: shop.catalog.v1.ProductService/CreateProduct->product.id_product
            qty:
                value: "5"
        aliases:
            restock:
                fields:
                    qty:
                        value: "7"
                terminal:
                    qty_on_hand: more than 0
        effects:
            qty_on_hand: {increase: shop.catalog.v1.ProductService/CreateProduct->price_minor, on: shop.catalog.v1.ProductService/CreateProduct}
        terminal:
            qty_on_hand: the level after the add, never negative
        status: draft
`))
	cat := catalogtest.Shop()
	f.Fuzz(func(t *testing.T, raw []byte) {
		o, err := LoadOverlayBytes("fuzz.yaml", raw)
		if err != nil {
			return
		}
		lib := NewLibrary([]*Overlay{o})
		_ = LintLibrary(lib, cat)
		for _, rpc := range lib.RPCs() {
			if _, err := cat.Lookup(rpc); err != nil {
				continue
			}
			targets := []string{rpc}
			if c, ok := lib.Get(rpc); ok {
				for _, alias := range StatedAliases(c) {
					targets = append(targets, rpc+"@"+alias)
				}
			}
			_, _ = BuildPlanWith(targets, lib, cat, "fuzz", PlanOptions{Auth: true, Profiles: []string{"clerk"}})
		}
	})
}

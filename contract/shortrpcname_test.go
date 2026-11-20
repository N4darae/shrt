package contract_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/contract"
)

func planShortName(t *testing.T, target, overlay string) *contract.Plan {
	t.Helper()
	p, err := contract.BuildPlan(target, shopLibrary(t, overlay), catalogtest.Shop(), "p")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range p.Notes {
		if strings.Contains(n, "not in the plan") || strings.Contains(n, "has no contract") {
			t.Errorf("plan note: %s", n)
		}
	}
	return p
}

func TestPlanWiresAFromWrittenWithAShortRPCName(t *testing.T) {
	p := planShortName(t, "shop.catalog.v1.StockService/AddStock", `apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    shop.catalog.v1.ProductService/CreateProduct:
        summary: adds a product
        exports: {product.id_product: the new product id}
        fields:
            sku: {value: SKU-1}
            price_minor: {value: "100"}
        status: draft
    shop.catalog.v1.StockService/AddStock:
        summary: adds stock
        fields:
            id_product: {from: "ProductService/CreateProduct->product.id_product"}
            qty: {value: "5"}
        status: draft
`)
	s, _ := p.Chain.Step("add_stock")
	if got := s.Body["id_product"]; got != "${create_product.product.id_product}" {
		t.Errorf("add_stock body id_product = %q, want ${create_product.product.id_product}", got)
	}
}

func TestPlanBindsASameAsWrittenWithAShortRPCName(t *testing.T) {
	p := planShortName(t, "shop.catalog.v1.ProductService/ListProducts", `apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    shop.catalog.v1.ProductService/CreateProduct:
        summary: adds a product
        fields:
            sku: {value: SKU-1}
            price_minor: {value: "100"}
        status: draft
    shop.catalog.v1.ProductService/ListProducts:
        summary: lists products
        fields:
            sku_prefix: {same_as: "ProductService/CreateProduct->sku"}
        status: draft
`)
	s, _ := p.Chain.Step("list_products")
	if got := s.Body["sku_prefix"]; got == "" || got == nil {
		t.Errorf("list_products body sku_prefix = %q, want it bound to what create_product sent", got)
	}
}

func TestPlanOrdersABeforeWrittenWithAShortRPCName(t *testing.T) {
	p := planShortName(t, "shop.catalog.v1.ProductService/CreateProduct", `apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    shop.customers.v1.CustomerService/CreateCustomer:
        summary: adds a customer
        fields:
            email: {value: a@example.com}
        before: [ProductService/CreateProduct]
        status: draft
    shop.catalog.v1.ProductService/CreateProduct:
        summary: adds a product
        fields:
            sku: {value: SKU-1}
            price_minor: {value: "100"}
        status: draft
`)
	want := []string{"shop.customers.v1.CustomerService/CreateCustomer", "shop.catalog.v1.ProductService/CreateProduct"}
	if strings.Join(p.Order, " ") != strings.Join(want, " ") {
		t.Errorf("order = %v, want %v", p.Order, want)
	}
}

func TestPlanUsesAContractKeyedByAShortRPCName(t *testing.T) {
	p := planShortName(t, "shop.catalog.v1.StockService/AddStock", `apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    StockService/AddStock:
        summary: adds stock
        fields:
            id_product: {value: P-1}
            qty: {value: "5"}
        status: draft
`)
	s, _ := p.Chain.Step("add_stock")
	if got := s.Body["id_product"]; got != "P-1" {
		t.Errorf("add_stock body id_product = %q, want P-1 from the contract", got)
	}
}

func TestAContractKeyedByAShortRPCNameIsNotOutOfReach(t *testing.T) {
	lib := shopLibrary(t, `apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    ProductService/CreateProduct:
        summary: adds a product
        fields:
            sku: {value: SKU-1}
            price_minor: {value: "100"}
        status: draft
    shop.catalog.v1.StockService/AddStock:
        summary: adds stock
        fields:
            id_product: {from: "shop.catalog.v1.ProductService/CreateProduct->product.id_product"}
            qty: {value: "5"}
        status: draft
`)
	if reach := contract.ReferencedOutsideLibrary(lib, catalogtest.Shop(), ""); !reach.Empty() {
		t.Fatalf("CreateProduct has a contract, got %v out of reach", reach.RPCs)
	}
}

func TestScaffoldChainWiresAFromWrittenWithAShortRPCName(t *testing.T) {
	lib := shopLibrary(t, `apiVersion: shrt/contract/v1
domain: catalog
rpcs:
    shop.catalog.v1.ProductService/CreateProduct:
        summary: adds a product
        exports: {product.id_product: the new product id}
        fields:
            sku: {value: SKU-1}
            price_minor: {value: "100"}
        status: draft
    shop.catalog.v1.StockService/AddStock:
        summary: adds stock
        fields:
            id_product: {from: "ProductService/CreateProduct->product.id_product"}
            qty: {value: "5"}
        status: draft
`)
	refs := []string{"shop.catalog.v1.ProductService/CreateProduct", "shop.catalog.v1.StockService/AddStock"}
	raw, _, err := contract.ScaffoldChain("c", "", refs, []string{"create", "add"}, lib, catalogtest.Shop())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "id_product: ${create.product.id_product}") {
		t.Errorf("add must read id_product from create:\n%s", raw)
	}
}

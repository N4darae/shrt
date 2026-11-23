package contract_test

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func unsignedItemsCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	f := func(name string, n int32, typ descriptorpb.FieldDescriptorProto_Type) *descriptorpb.FieldDescriptorProto {
		return &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Number: proto.Int32(n), Type: typ.Enum(),
			Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()}
	}
	status := f("status", 1, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE)
	status.TypeName = proto.String(".items.v1.Status")
	file := &descriptorpb.FileDescriptorProto{
		Name: proto.String("items.proto"), Package: proto.String("items.v1"), Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("Status"), Field: []*descriptorpb.FieldDescriptorProto{f("code", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING)}},
			{Name: proto.String("CreateItemRequest"), Field: []*descriptorpb.FieldDescriptorProto{
				f("name", 1, descriptorpb.FieldDescriptorProto_TYPE_STRING),
				f("qty", 2, descriptorpb.FieldDescriptorProto_TYPE_UINT64),
				f("weight", 3, descriptorpb.FieldDescriptorProto_TYPE_UINT32),
			}},
			{Name: proto.String("CreateItemResponse"), Field: []*descriptorpb.FieldDescriptorProto{
				status, f("id_item", 2, descriptorpb.FieldDescriptorProto_TYPE_STRING),
			}},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("ItemService"), Method: []*descriptorpb.MethodDescriptorProto{{
			Name: proto.String("CreateItem"), InputType: proto.String(".items.v1.CreateItemRequest"), OutputType: proto.String(".items.v1.CreateItemResponse"),
		}}}},
	}
	raw, err := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{file}})
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func planWithEnvelope(t *testing.T, target string, cat *catalog.Catalog, overlay string) *contract.Plan {
	t.Helper()
	chain.SetEnvelope("status.code", "SUCCESS")
	t.Cleanup(func() { chain.SetEnvelope("", "") })
	p, err := contract.BuildPlan(target, shopLibrary(t, overlay), cat, "p")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPlanSendsNoNegativeValueToAnUnsignedField(t *testing.T) {
	cat := unsignedItemsCatalog(t)
	p := planWithEnvelope(t, "items.v1.ItemService/CreateItem", cat, `apiVersion: shrt/contract/v1
domain: items
rpcs:
    items.v1.ItemService/CreateItem:
        summary: adds an item
        required: [name]
        fields:
            name: {value: widget}
            qty: {value: "3"}
            weight: {value: "7", note: at least 0}
        failures:
            - connect_code: invalid_argument
              reason: bad qty
              field: qty
              when: qty is zero or negative
        status: draft
`)
	for _, i := range chain.Lint(p.Chain, cat) {
		if i.Severity == chain.SeverityError {
			t.Errorf("chain lint error: [%s] %s", i.Step, i.Message)
		}
	}
	if got := bodyAt(t, planStep(t, p, "create_item_qty_zero"), "qty"); got != "0" {
		t.Errorf("the zero half of the when: is still probed, got qty %s", got)
	}
	if got := bodyAt(t, planStep(t, p, "create_item_weight_min"), "weight"); got != "0" {
		t.Errorf("the stated minimum of 0 is still probed, got weight %s", got)
	}
}

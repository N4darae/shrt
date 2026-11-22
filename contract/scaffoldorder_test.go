package contract_test

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/contract"
)

const bankOverlay = `apiVersion: shrt/contract/v1
domain: bank
rpcs:
    bank.v1.AccountService/CreateAccount:
        summary: opens an account
    bank.v1.AccountService/Transfer:
        summary: moves money between two accounts
        fields:
            from_id_account:
                from: bank.v1.AccountService/CreateAccount->account.id_account
            to_id_account:
                from: bank.v1.AccountService/CreateAccount->account.id_account
`

func bankCatalog(t *testing.T) *catalog.Catalog {
	str := descriptorpb.FieldDescriptorProto_TYPE_STRING
	i64 := descriptorpb.FieldDescriptorProto_TYPE_INT64
	msg := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
	opt := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL
	field := func(name string, n int32, typ *descriptorpb.FieldDescriptorProto_Type, typeName string) *descriptorpb.FieldDescriptorProto {
		f := &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Number: proto.Int32(n), Type: typ, Label: &opt}
		if typeName != "" {
			f.TypeName = proto.String(typeName)
		}
		return f
	}
	message := func(name string, fields ...*descriptorpb.FieldDescriptorProto) *descriptorpb.DescriptorProto {
		return &descriptorpb.DescriptorProto{Name: proto.String(name), Field: fields}
	}
	method := func(name, in, out string) *descriptorpb.MethodDescriptorProto {
		return &descriptorpb.MethodDescriptorProto{Name: proto.String(name), InputType: proto.String(in), OutputType: proto.String(out)}
	}
	file := &descriptorpb.FileDescriptorProto{
		Name: proto.String("bank.proto"), Package: proto.String("bank.v1"), Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			message("Account", field("id_account", 1, &str, "")),
			message("CreateAccountRequest", field("name", 1, &str, "")),
			message("CreateAccountResponse", field("account", 1, &msg, ".bank.v1.Account")),
			message("TransferRequest", field("from_id_account", 1, &str, ""), field("to_id_account", 2, &str, ""), field("amount_minor", 3, &i64, "")),
			message("TransferResponse", field("id_transfer", 1, &str, "")),
		},
		Service: []*descriptorpb.ServiceDescriptorProto{{
			Name: proto.String("AccountService"),
			Method: []*descriptorpb.MethodDescriptorProto{
				method("CreateAccount", ".bank.v1.CreateAccountRequest", ".bank.v1.CreateAccountResponse"),
				method("Transfer", ".bank.v1.TransferRequest", ".bank.v1.TransferResponse"),
			},
		}},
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

func TestChainScaffoldWiresProducersTheSameWayEveryTime(t *testing.T) {
	o, err := contract.LoadOverlayBytes("bank.yaml", []byte(bankOverlay))
	if err != nil {
		t.Fatal(err)
	}
	lib := contract.NewLibrary([]*contract.Overlay{o})
	cat := bankCatalog(t)
	refs := []string{"bank.v1.AccountService/CreateAccount", "bank.v1.AccountService/CreateAccount", "bank.v1.AccountService/Transfer"}
	ids := []string{"create_account", "create_account_2", "transfer"}
	seen := map[string]int{}
	for range 100 {
		raw, _, err := contract.ScaffoldChain("t", "", refs, ids, lib, cat)
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, l := range strings.Split(string(raw), "\n") {
			if strings.Contains(l, "id_account: ${") {
				lines = append(lines, strings.TrimSpace(l))
			}
		}
		seen[strings.Join(lines, " | ")]++
	}
	if len(seen) > 1 {
		t.Errorf("the same inputs scaffolded %d different chains", len(seen))
	}
}

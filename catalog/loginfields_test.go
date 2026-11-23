package catalog_test

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/catalog/catalogtest"
)

func TestLoginGuessNamesFieldsTheRequestActuallyHas(t *testing.T) {
	found := catalog.DetectLogins(catalogtest.New())
	if len(found) == 0 {
		t.Fatal("no login candidate in the fixture")
	}
	c := found[0]
	real := map[string]bool{}
	for _, f := range catalog.DescribeMessage(c.Method.Input()).Fields {
		real[f.Name] = true
	}
	for _, name := range []string{c.UserField, c.PasswordName} {
		if name == "" {
			continue
		}
		if !real[name] {
			t.Errorf("the guessed auth body names %q, which is not a field of %s. shrt writes this into "+
				"config.yaml, so the very first run dies with 'unknown field' — and the adopter has no "+
				"reason to suspect the guess rather than their own backend", name, c.Method.Input().FullName())
		}
	}
}

func TestLoginDetectionSkipsTokenTypeForTheToken(t *testing.T) {
	opt := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()
	field := func(name string, n int32, typ descriptorpb.FieldDescriptorProto_Type) *descriptorpb.FieldDescriptorProto {
		return &descriptorpb.FieldDescriptorProto{Name: proto.String(name), Number: proto.Int32(n), Type: typ.Enum(), Label: opt}
	}
	str := descriptorpb.FieldDescriptorProto_TYPE_STRING
	fd := &descriptorpb.FileDescriptorProto{Name: proto.String("z.proto"), Package: proto.String("z"), Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("LoginRequest"), Field: []*descriptorpb.FieldDescriptorProto{field("username", 1, str), field("password", 2, str)}},
			{Name: proto.String("LoginResponse"), Field: []*descriptorpb.FieldDescriptorProto{
				field("token_type", 1, str), field("auth_token", 2, str), field("expires_at", 3, descriptorpb.FieldDescriptorProto_TYPE_INT64)}},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("AuthService"), Method: []*descriptorpb.MethodDescriptorProto{
			{Name: proto.String("Login"), InputType: proto.String(".z.LoginRequest"), OutputType: proto.String(".z.LoginResponse")}}}}}
	raw, _ := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{fd}})
	cat, err := catalog.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	found := catalog.DetectLogins(cat)
	if len(found) != 1 || found[0].TokenPath != "auth_token" {
		t.Fatalf("token_type names the scheme, not the token: %+v", found)
	}
}

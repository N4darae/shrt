package doctor_test

import (
	"context"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/config"
	"github.com/N4darae/shrt/doctor"
)

func TestConventionsAcceptsAnEnvelopePathInItsWireSpelling(t *testing.T) {
	str := descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()
	opt := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()
	fd := &descriptorpb.FileDescriptorProto{Name: proto.String("z.proto"), Package: proto.String("z"), Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("ErrorInfo"), Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("error_code"), JsonName: proto.String("errorCode"), Number: proto.Int32(1), Type: str, Label: opt}}},
			{Name: proto.String("Req"), Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("id"), JsonName: proto.String("id"), Number: proto.Int32(1), Type: str, Label: opt}}},
			{Name: proto.String("Resp"), Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("error_info"), JsonName: proto.String("errorInfo"), Number: proto.Int32(1),
				Type: descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(), TypeName: proto.String(".z.ErrorInfo"), Label: opt}}},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("S"), Method: []*descriptorpb.MethodDescriptorProto{
			{Name: proto.String("Get"), InputType: proto.String(".z.Req"), OutputType: proto.String(".z.Resp")}}}}}
	raw, _ := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{fd}})
	cat, err := catalog.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	path := "errorInfo.errorCode"
	if err := chain.ValidateEnvelopeIn(cat, path); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Root = t.TempDir()
	cfg.Conventions.EnvelopePath = path
	rep := doctor.Run(context.Background(), cfg, doctor.Options{Catalog: func(*config.Config) (*catalog.Catalog, error) { return cat, nil }})
	for _, f := range rep.Findings {
		if f.Check == doctor.CheckConventions && f.Level == doctor.LevelError {
			t.Fatalf("run accepts %s, so doctor does too: %s", path, f.Detail)
		}
	}
}

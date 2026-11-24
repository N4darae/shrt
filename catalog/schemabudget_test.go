package catalog_test

import (
	"fmt"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/N4darae/shrt/catalog"
)

func describeNodes(fs []*catalog.Field) int {
	n := len(fs)
	for _, f := range fs {
		n += describeNodes(f.Fields)
	}
	return n
}

func TestADenselyCrossReferencedSchemaIsDescribedWithinABudget(t *testing.T) {
	for _, n := range []int{10} {
		var msgs []*descriptorpb.DescriptorProto
		for i := 0; i < n; i++ {
			m := &descriptorpb.DescriptorProto{Name: proto.String(fmt.Sprintf("M%d", i))}
			for j := 0; j < n; j++ {
				m.Field = append(m.Field, &descriptorpb.FieldDescriptorProto{Name: proto.String(fmt.Sprintf("f%d", j)), Number: proto.Int32(int32(j + 1)),
					Type: descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(), TypeName: proto.String(fmt.Sprintf(".z.M%d", (i+j+1)%n)),
					Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()})
			}
			msgs = append(msgs, m)
		}
		fd := &descriptorpb.FileDescriptorProto{Name: proto.String("z.proto"), Package: proto.String("z"), Syntax: proto.String("proto3"), MessageType: msgs,
			Service: []*descriptorpb.ServiceDescriptorProto{{Name: proto.String("S"), Method: []*descriptorpb.MethodDescriptorProto{
				{Name: proto.String("Get"), InputType: proto.String(".z.M0"), OutputType: proto.String(".z.M0")}}}}}
		raw, _ := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{fd}})
		cat, err := catalog.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		m, err := cat.Lookup("S/Get")
		if err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		d := catalog.DescribeMessage(m.Output())
		catalog.DetectLogins(cat)
		catalog.DetectItemEnvelope(cat, "error.code")
		if nodes, took := describeNodes(d.Fields), time.Since(start); nodes > 6000 || took > 2*time.Second {
			t.Fatalf("%d types x %d message fields: %d nodes in %v", n, n, nodes, took)
		}
	}
}

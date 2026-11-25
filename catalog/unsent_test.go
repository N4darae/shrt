package catalog_test

import (
	"encoding/json"
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/namecase"
)

func TestUnsentDefaultOnlyForProto3ZeroValues(t *testing.T) {
	cat := catalogtest.New()
	m, err := cat.Lookup("ThingService/Fetch")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path string
		v    any
		want bool
	}{
		{"total", float64(0), true},
		{"total", float64(3), false},
		{"name", "", true},
		{"name", "x", false},
		{"error", nil, true},
		{"error", map[string]any{"code": ""}, false},
		{"error.code", "", true},
		{"nope", "", false},
	}
	for _, c := range cases {
		if got := catalog.UnsentDefault(m.Output(), c.path, c.v); got != c.want {
			t.Errorf("UnsentDefault(%s, %v) = %v, want %v", c.path, c.v, got, c.want)
		}
	}
}

func parseFiles(t *testing.T, files ...*descriptorpb.FileDescriptorProto) *catalog.Catalog {
	t.Helper()
	raw, err := proto.Marshal(&descriptorpb.FileDescriptorSet{File: files})
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func messageOf(t *testing.T, cat *catalog.Catalog, name string) protoreflect.MessageDescriptor {
	t.Helper()
	mt, err := cat.Types().FindMessageByName(protoreflect.FullName(name))
	if err != nil {
		t.Fatal(err)
	}
	return mt.Descriptor()
}

func TestAnUnsentFieldWithPresenceIsItsDefaultAsNull(t *testing.T) {
	item := func(pkg, syntax string, edition *descriptorpb.Edition) *descriptorpb.FileDescriptorProto {
		str := descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()
		optional := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()
		return &descriptorpb.FileDescriptorProto{
			Name: proto.String(pkg + ".proto"), Package: proto.String(pkg), Syntax: proto.String(syntax), Edition: edition,
			MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Item"), Field: []*descriptorpb.FieldDescriptorProto{
				{Name: proto.String("id"), JsonName: proto.String("id"), Number: proto.Int32(1), Type: str, Label: optional},
				{Name: proto.String("note"), JsonName: proto.String("note"), Number: proto.Int32(2), Type: str, Label: optional},
			}}},
		}
	}
	cat := parseFiles(t, item("p2", "proto2", nil), item("ed", "editions", descriptorpb.Edition_EDITION_2023.Enum()))
	for _, pkg := range []string{"p2", "ed"} {
		md := messageOf(t, cat, pkg+".Item")
		record, err := cat.Canonicalize(md, []byte(`{"id":"a"}`))
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if err := json.Unmarshal(record, &v); err != nil {
			t.Fatal(err)
		}
		if note, ok := v["note"]; !ok || !catalog.UnsentDefault(md, "note", note) {
			t.Errorf("%s: the server did not send note and the record holds %s; that is its unsent default", pkg, record)
		}
		if catalog.UnsentDefault(md, "note", "") {
			t.Errorf("%s: a field with presence holding \"\" was sent", pkg)
		}
	}
}

func TestAGroupFieldIsNamedAsTheRecordHoldsIt(t *testing.T) {
	str, group := descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(), descriptorpb.FieldDescriptorProto_TYPE_GROUP.Enum()
	optional := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum()
	cat := parseFiles(t, &descriptorpb.FileDescriptorProto{
		Name: proto.String("g.proto"), Package: proto.String("g"), Syntax: proto.String("proto2"),
		MessageType: []*descriptorpb.DescriptorProto{{
			Name:       proto.String("Reply"),
			Field:      []*descriptorpb.FieldDescriptorProto{{Name: proto.String("mygroup"), Number: proto.Int32(1), Type: group, Label: optional, TypeName: proto.String(".g.Reply.MyGroup")}},
			NestedType: []*descriptorpb.DescriptorProto{{Name: proto.String("MyGroup"), Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("code"), Number: proto.Int32(2), Type: str, Label: optional}}}},
		}},
	})
	md := messageOf(t, cat, "g.Reply")
	record, err := cat.Canonicalize(md, []byte(`{"MyGroup":{"code":"OK"}}`))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(record, &v); err != nil {
		t.Fatal(err)
	}
	name := catalog.DescribeMessage(md).Fields[0].Name
	if _, ok := namecase.LookupKey(v, name); !ok {
		t.Errorf("the schema names the group %q, which the record %s does not hold", name, record)
	}
	if unknown := catalog.UnknownFields(md, record); len(unknown) > 0 {
		t.Errorf("the record's own group key is reported undeclared: %v", unknown)
	}
	if scaffold := catalog.Scaffold(md); scaffold["MyGroup"] == nil {
		t.Errorf("a scaffold writes the group as protojson reads it: %v", scaffold)
	}
}

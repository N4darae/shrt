package catalogtest

import (
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func RolesDescriptor() []byte {
	i64 := descriptorpb.FieldDescriptorProto_TYPE_INT64
	file := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("shrt/roles/v1/roles.proto"),
		Package: proto.String("shrt.roles.v1"),
		Syntax:  proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{
			message("StaffLoginRequest", str("username", 1), str("password", 2)),
			message("PatientLoginRequest", str("email", 1), str("pin", 2)),
			message("LoginResponse", str("access_token", 1), num("expires_at", 2, i64)),
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			service("AuthService",
				method("PatientLogin", ".shrt.roles.v1.PatientLoginRequest", ".shrt.roles.v1.LoginResponse"),
				method("StaffLogin", ".shrt.roles.v1.StaffLoginRequest", ".shrt.roles.v1.LoginResponse"),
			),
		},
	}
	raw, err := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{file}})
	if err != nil {
		panic(err)
	}
	return raw
}

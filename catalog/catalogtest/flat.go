package catalogtest

import (
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/N4darae/shrt/catalog"
)

func FlatDescriptor() []byte {
	raw, err := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{flatFile()}})
	if err != nil {
		panic(err)
	}
	return raw
}

func Flat() *catalog.Catalog {
	cat, err := catalog.Parse(FlatDescriptor())
	if err != nil {
		panic(err)
	}
	return cat
}

func flatFile() *descriptorpb.FileDescriptorProto {
	i64 := descriptorpb.FieldDescriptorProto_TYPE_INT64
	return &descriptorpb.FileDescriptorProto{
		Name:    proto.String("shrt/flat/v1/flat.proto"),
		Package: proto.String("shrt.flat.v1"),
		Syntax:  proto.String("proto3"),
		EnumType: []*descriptorpb.EnumDescriptorProto{
			enum("BookingStatus", "BOOKING_STATUS_UNSPECIFIED", "BOOKING_STATUS_BOOKED", "BOOKING_STATUS_CANCELLED"),
		},
		MessageType: []*descriptorpb.DescriptorProto{
			message("Result", str("code", 1)),
			message("Slot", str("slot_id", 1), str("doctor_id", 2), num("starts_at", 3, i64), num("remaining_capacity", 4, i64), num("held", 5, i64)),
			message("HoldRequest", str("slot_id", 1), num("count", 2, i64)),
			message("HoldResponse", msg("result", 1, ".shrt.flat.v1.Result")),
			message("RescheduleRequest", str("slot_id", 1), num("starts_at", 2, i64)),
			message("SlotRef", str("slot_id", 1)),
			message("GetSlotResponse", msg("result", 1, ".shrt.flat.v1.Result"), msg("slot", 2, ".shrt.flat.v1.Slot")),
			message("CreateDoctorRequest", str("full_name", 1)),
			message("CreateDoctorResponse", msg("result", 1, ".shrt.flat.v1.Result"), str("doctor_id", 2)),
			message("DoctorLoginResponse", msg("result", 1, ".shrt.flat.v1.Result"), str("access_token", 2)),
			message("OpenSlotRequest", str("doctor_id", 1), num("starts_at", 2, i64), num("capacity", 3, i64)),
			message("OpenSlotResponse", msg("result", 1, ".shrt.flat.v1.Result"), str("slot_id", 2)),
			message("ListSlotsRequest", str("doctor_id", 1)),
			message("ListSlotsResponse", msg("result", 1, ".shrt.flat.v1.Result"), repeated(msg("slots", 2, ".shrt.flat.v1.Slot"))),
			message("ListSlotsPagedRequest", str("doctor_id", 1), num("page_size", 2, i64), str("page_token", 3)),
			message("ListSlotsPagedResponse", msg("result", 1, ".shrt.flat.v1.Result"), repeated(msg("slots", 2, ".shrt.flat.v1.Slot")), str("next_page_token", 3)),
			message("Booking", str("booking_id", 1), str("slot_id", 2), enumField("status", 3, ".shrt.flat.v1.BookingStatus")),
			message("BookingRef", str("booking_id", 1)),
			message("GetBookingResponse", msg("result", 1, ".shrt.flat.v1.Result"), msg("booking", 2, ".shrt.flat.v1.Booking")),
			message("CancelRequest", str("booking_id", 1), str("reason", 2)),
			message("CancelResponse", msg("result", 1, ".shrt.flat.v1.Result"), enumField("status", 2, ".shrt.flat.v1.BookingStatus")),
			message("CancelManyRequest", repeated(str("booking_ids", 1))),
			message("ItemResult", msg("result", 1, ".shrt.flat.v1.Result"), str("booking_id", 2)),
			message("CancelManyResponse", msg("result", 1, ".shrt.flat.v1.Result"), repeated(msg("items", 2, ".shrt.flat.v1.ItemResult"))),
			message("AttendResponse", msg("result", 1, ".shrt.flat.v1.Result"), str("visit_id", 2)),
			message("BookRequest", str("slot_id", 1)),
			message("BookResponse", msg("result", 1, ".shrt.flat.v1.Result"), str("booking_id", 2)),
			message("ListBookingsResponse", msg("result", 1, ".shrt.flat.v1.Result"), repeated(msg("bookings", 2, ".shrt.flat.v1.Booking"))),
			message("Confirmation", str("confirmation_id", 1), str("booking_id", 2)),
			message("ConfirmRequest", str("booking_id", 1)),
			message("ConfirmResponse", msg("result", 1, ".shrt.flat.v1.Result"), str("confirmation_id", 2)),
			message("ListConfirmationsResponse", msg("result", 1, ".shrt.flat.v1.Result"), repeated(msg("confirmations", 2, ".shrt.flat.v1.Confirmation"))),
		},
		Service: []*descriptorpb.ServiceDescriptorProto{
			service("ScheduleService",
				method("CreateDoctor", ".shrt.flat.v1.CreateDoctorRequest", ".shrt.flat.v1.CreateDoctorResponse"),
				method("AddDoctor", ".shrt.flat.v1.CreateDoctorRequest", ".shrt.flat.v1.CreateDoctorResponse"),
				method("DoctorLogin", ".shrt.flat.v1.CreateDoctorRequest", ".shrt.flat.v1.DoctorLoginResponse"),
				method("OpenSlot", ".shrt.flat.v1.OpenSlotRequest", ".shrt.flat.v1.OpenSlotResponse"),
				method("ListSlots", ".shrt.flat.v1.ListSlotsRequest", ".shrt.flat.v1.ListSlotsResponse"),
				method("ListSlotsPaged", ".shrt.flat.v1.ListSlotsPagedRequest", ".shrt.flat.v1.ListSlotsPagedResponse"),
				method("Book", ".shrt.flat.v1.BookRequest", ".shrt.flat.v1.BookResponse"),
				method("ListBookings", ".shrt.flat.v1.ListSlotsRequest", ".shrt.flat.v1.ListBookingsResponse"),
				method("Hold", ".shrt.flat.v1.HoldRequest", ".shrt.flat.v1.HoldResponse"),
				method("Reschedule", ".shrt.flat.v1.RescheduleRequest", ".shrt.flat.v1.HoldResponse"),
				method("GetSlot", ".shrt.flat.v1.SlotRef", ".shrt.flat.v1.GetSlotResponse"),
				method("GetBooking", ".shrt.flat.v1.BookingRef", ".shrt.flat.v1.GetBookingResponse"),
				method("Cancel", ".shrt.flat.v1.CancelRequest", ".shrt.flat.v1.CancelResponse"),
				method("CancelMany", ".shrt.flat.v1.CancelManyRequest", ".shrt.flat.v1.CancelManyResponse"),
				method("Attend", ".shrt.flat.v1.BookingRef", ".shrt.flat.v1.AttendResponse"),
				method("Confirm", ".shrt.flat.v1.ConfirmRequest", ".shrt.flat.v1.ConfirmResponse"),
				method("ListConfirmations", ".shrt.flat.v1.ListSlotsRequest", ".shrt.flat.v1.ListConfirmationsResponse"),
			),
		},
	}
}

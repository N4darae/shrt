package contract

import "testing"

func TestAStateNamedByItsWholeEnumValueIsRecognised(t *testing.T) {
	values := []string{"BOOKING_STATUS_BOOKED", "BOOKING_STATUS_CANCELLED"}
	short := enumShort(append([]string{"BOOKING_STATUS_UNSPECIFIED"}, values...))
	if got := failureState(Failure{Reason: "INVALID_STATE", When: "the booking is BOOKING_STATUS_CANCELLED"}, values, short); got != "BOOKING_STATUS_CANCELLED" {
		t.Fatalf("a failure whose when: names BOOKING_STATUS_CANCELLED is about that state, got %q", got)
	}
	if got := stateIn([]string{"BOOKING_STATUS_CANCELLED after success"}, values, short); got != "BOOKING_STATUS_CANCELLED" {
		t.Fatalf("a write whose terminal says BOOKING_STATUS_CANCELLED moves the booking there, got %q", got)
	}
}

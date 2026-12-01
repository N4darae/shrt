package contract

import (
	"strings"
	"testing"
)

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

func TestAStateCountsOnlyWhenTheTextSaysItOfTheRecord(t *testing.T) {
	patient := []string{"PATIENT_STATUS_ACTIVE", "PATIENT_STATUS_INACTIVE"}
	ps := enumShort(append([]string{"PATIENT_STATUS_UNSPECIFIED"}, patient...))
	appt := []string{"APPOINTMENT_STATUS_BOOKED", "APPOINTMENT_STATUS_CANCELLED", "APPOINTMENT_STATUS_CHECKED_IN", "APPOINTMENT_STATUS_COMPLETED"}
	as := enumShort(append([]string{"APPOINTMENT_STATUS_UNSPECIFIED"}, appt...))
	for _, tc := range []struct {
		when, noun string
		values     []string
		short      map[string]string
		want       string
	}{
		{"this patient already holds an active appointment in this slot", "patient", patient, ps, ""},
		{"the patient is PATIENT_STATUS_INACTIVE", "patient", patient, ps, "PATIENT_STATUS_INACTIVE"},
		{"an inactive patient books", "patient", patient, ps, "PATIENT_STATUS_INACTIVE"},
		{"the appointment is CANCELLED, CHECKED_IN or COMPLETED", "appointment", appt, as,
			"APPOINTMENT_STATUS_CANCELLED APPOINTMENT_STATUS_CHECKED_IN APPOINTMENT_STATUS_COMPLETED"},
		{"the appointment is not CHECKED_IN", "appointment", appt, as,
			"APPOINTMENT_STATUS_BOOKED APPOINTMENT_STATUS_CANCELLED APPOINTMENT_STATUS_COMPLETED"},
		{"the appointment is not BOOKED or CHECKED_IN", "appointment", appt, as,
			"APPOINTMENT_STATUS_CANCELLED APPOINTMENT_STATUS_COMPLETED"},
		{"the patient is not found", "patient", patient, ps, ""},
	} {
		got := strings.Join(statesOf(Failure{Reason: "X", When: tc.when}, tc.values, tc.short, tc.noun), " ")
		if got != tc.want {
			t.Errorf("%q of a %s names %q, got %q", tc.when, tc.noun, tc.want, got)
		}
	}
}

func TestALooseStateMatchReadsNotAsEveryOtherState(t *testing.T) {
	values := []string{"BOOKING_STATUS_BOOKED", "BOOKING_STATUS_CANCELLED", "BOOKING_STATUS_DONE"}
	short := enumShort(append([]string{"BOOKING_STATUS_UNSPECIFIED"}, values...))
	got := strings.Join(failureStates(Failure{Reason: "X", When: "it is not BOOKED"}, values, short), " ")
	if got != "BOOKING_STATUS_CANCELLED BOOKING_STATUS_DONE" {
		t.Fatalf("\"not BOOKED\" refuses every other state, got %q", got)
	}
}

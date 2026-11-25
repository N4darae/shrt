package contract

import "testing"

func TestAnOtherValueKeepsTheShapeOfADigitString(t *testing.T) {
	for in, want := range map[string]string{"4821": "4822", "0019": "0010", "ann@example.test": "ann-other@example.test", "widget": "widget-other"} {
		if got, ok := otherValue(in, "string", "other"); !ok || got != want {
			t.Errorf("otherValue(%q) = %v %v, want %q", in, got, ok, want)
		}
	}
}

func TestAScreamingReasonIsReadAsAUniquenessRefusal(t *testing.T) {
	for reason, want := range map[string]string{"ALREADY_EXISTS": "", "EMAIL_TAKEN": "Email", "DUPLICATE_SKU": "Sku", "EmailTaken": "Email"} {
		if noun, ok := uniquenessNoun(Failure{Reason: reason}); !ok || noun != want {
			t.Errorf("%s: got %q %v, want %q", reason, noun, ok, want)
		}
	}
	if _, ok := uniquenessNoun(Failure{Reason: "INVALID_ARGUMENT"}); ok {
		t.Error("INVALID_ARGUMENT is no uniqueness refusal")
	}
}

func TestAStepIdFromAnUpperCaseReasonReadsAsWords(t *testing.T) {
	for in, want := range map[string]string{"OVERPAYMENT": "overpayment", "SLOT_FULL": "slot_full", "SlotFull": "slot_full", "BookAppointment": "book_appointment"} {
		if got := defaultID(in); got != want {
			t.Errorf("defaultID(%q) = %q, want %q", in, got, want)
		}
	}
}

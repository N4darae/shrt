package contract

import (
	"testing"

	"github.com/N4darae/shrt/chain"
)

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

func TestAStepExpectingARefusalCodeInTheEnvelopeIsARefusal(t *testing.T) {
	chain.SetEnvelope("result.code", "SUCCESS")
	defer chain.SetEnvelope("", "")
	for want, e := range map[bool]chain.Expectation{
		true:  {Path: "result.code", Equals: "INVALID_CREDENTIALS"},
		false: {Path: "result.code", Equals: "SUCCESS"},
	} {
		if got := isRefusalStep(&chain.Step{Expect: []chain.Expectation{e}}); got != want {
			t.Errorf("%+v: refusal %v, want %v", e, got, want)
		}
	}
}

func TestAStatedUniqueMakesAFailureAUniquenessRefusalWhateverItsWording(t *testing.T) {
	plain := Failure{Reason: "ALREADY_BOOKED", When: "the same patient books the same slot again"}
	if _, ok := uniquenessNoun(plain); ok {
		t.Fatal("nothing in this wording says uniqueness")
	}
	plain.Unique = &UniqueCompare{Case: UniqueCaseExact}
	if _, ok := uniquenessNoun(plain); !ok {
		t.Fatal("unique: states how the backend compares the values, so the failure is a uniqueness refusal")
	}
}

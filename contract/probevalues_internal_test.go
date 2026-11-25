package contract

import "testing"

func TestAnOtherValueKeepsTheShapeOfADigitString(t *testing.T) {
	for in, want := range map[string]string{"4821": "4822", "0019": "0010", "ann@example.test": "ann-other@example.test", "widget": "widget-other"} {
		if got, ok := otherValue(in, "string", "other"); !ok || got != want {
			t.Errorf("otherValue(%q) = %v %v, want %q", in, got, ok, want)
		}
	}
}

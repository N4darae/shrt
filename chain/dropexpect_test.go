package chain

import (
	"strings"
	"testing"
)

func TestDroppingAnExpectationKeepsTheRestOfTheFileAsWritten(t *testing.T) {
	raw := []byte(`apiVersion: shrt/v1
name: fees
steps:
    - id: cancel_late
      call: S/Cancel
      body:
        id: x
      expect:
        - path: result.code
          equals: SUCCESS
        - path: fee_cents
          equals: "2500"
        - path: fee_invoice_id
          not_empty: true
      description: cancels two hours ahead
    - id: read
      call: S/Get
      expect:
        - path: fee_cents
          equals: "2500"
`)
	out, ok := DropExpectations(raw, "fees.yaml", map[string][]string{"cancel_late": {"fee_cents", "fee_invoice_id"}})
	if !ok {
		t.Fatal("not edited")
	}
	c, err := loadBytes(out, "fees.yaml")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := c.Step("cancel_late")
	if len(st.Expect) != 1 || st.Expect[0].Path != "result.code" || st.Description != "cancels two hours ahead" {
		t.Fatalf("cancel_late keeps its verdict and description, without the fee checks:\n%s", out)
	}
	read, _ := c.Step("read")
	if len(read.Expect) != 1 {
		t.Fatalf("another step's expectation on the same path stays:\n%s", out)
	}
	if !strings.Contains(string(out), "      body:\n        id: x\n") {
		t.Fatalf("the rest of the file is left as written:\n%s", out)
	}
}

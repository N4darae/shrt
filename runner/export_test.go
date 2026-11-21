package runner_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/runner"
)

func TestEveryMissingExportIsReportedInNameOrder(t *testing.T) {
	r := bareRunner(t, answering(200, "application/json", `{"error":{"code":"OK"},"id":"t1","name":"w"}`), nil)
	for range 20 {
		s := step("create", "ThingService/Create", thing("w"))
		s.Export = map[string]string{"c_x": "x", "b_total": "totl"}
		rec := run(t, r, normalized(t, flow(s)), runner.Options{})
		got := rec.Steps[0].Error
		b, c := strings.Index(got, `export "b_total"`), strings.Index(got, `export "c_x"`)
		if b < 0 || c < b {
			t.Fatalf("both missing exports, b_total first: %s", got)
		}
	}
}

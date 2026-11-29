package diff

import (
	"encoding/json"
	"testing"

	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/runner"
)

func FuzzComparingTwoResponsesNeverPanics(f *testing.F) {
	f.Add([]byte(`{"items":[{"id":"a","n":1},{"id":"b","n":2}],"total":"3"}`), []byte(`{"items":[{"id":"b","n":2},{"id":"c"}],"total":3}`))
	f.Add([]byte(`{"a":{"b":[[1],[2,{"c":null}]]}}`), []byte(`[]`))
	f.Fuzz(func(t *testing.T, before, after []byte) {
		var got any
		if json.Unmarshal(after, &got) != nil || !json.Valid(before) {
			return
		}
		expect := []chain.ExpectResult{}
		for _, e := range []chain.Expectation{
			{Path: "items.0.id", Equals: "a"},
			{Path: "items", Includes: map[string]any{"id": "b"}},
			{Path: "items.2", Exists: boolRef(false)},
			{Path: "total", NotEmpty: true},
		} {
			expect = append(expect, e.Evaluate(got))
		}
		step := func(raw []byte, ex []chain.ExpectResult) *runner.StepRecord {
			return &runner.StepRecord{Index: 1, ID: "list", Call: "S/List", Status: runner.StatusFailed, Response: raw, Expect: ex}
		}
		a := &runner.Record{RunID: "a", Chain: "c", Steps: []*runner.StepRecord{step(before, nil)}}
		b := &runner.Record{RunID: "b", Chain: "c", Steps: []*runner.StepRecord{step(after, expect)}}
		_ = CompareRunsSkipping(a, b, []string{"**.n"}, Fixtures{})
		_ = runner.ReorderedPaths(b.Steps[0])
	})
}

func boolRef(b bool) *bool { return &b }

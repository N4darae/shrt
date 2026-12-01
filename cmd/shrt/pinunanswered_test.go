package main

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/runner"
)

func TestPinSaysWhereToAssertAPathALaterStepCouldNotRead(t *testing.T) {
	rec := &runner.Record{Steps: []*runner.StepRecord{
		{ID: "list", Status: runner.StatusPassed},
		{ID: "get_first", Status: runner.StatusFailed,
			Error: `unresolved reference ${list.appointments.0.appointment_id}: step "list" answered without appointments.0.appointment_id (appointments is [])`},
	}}
	got := unansweredRefs(rec)
	if !strings.Contains(got, "add {path: appointments.0.appointment_id, exists: true} to list's expect") {
		t.Fatalf("get_first failed reading what list left out, so pin says to assert it on list: %q", got)
	}
	if unansweredRefs(&runner.Record{Steps: []*runner.StepRecord{{ID: "a", Status: runner.StatusFailed, Error: "boom"}}}) != "" {
		t.Fatal("a failure that is no unresolved reference gets no hint")
	}
}

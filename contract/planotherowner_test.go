package contract_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/contract"
)

func TestPlanCallsAnOwnedRecordAsAnotherOwnerWhenTheContractRefusesIt(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatStatesOverlay, `        summary: reads one booking with its status
        required: [booking_id]`, `        summary: reads one booking with its status; a doctor only bookings of their own slots
        requires_role: [staff, doctor]
        required: [booking_id]
        failures:
            - reason: PERMISSION_DENIED
              when: a doctor reads another doctor's booking`, 1)
	bare, err := contract.BuildPlanWith([]string{"shrt.flat.v1.ScheduleService/GetBooking"}, libraryFrom(t, overlay), catalogtest.Flat(), "get",
		contract.PlanOptions{Auth: true})
	if err != nil {
		t.Fatal(err)
	}
	gaps := strings.Join(bare.GapNotes(), "\n")
	if !strings.Contains(gaps, "add auth.profiles.doctor") || strings.Contains(gaps, "no planned step expects PERMISSION_DENIED") {
		t.Fatalf("with no doctor profile the probe cannot run, and the gap must say which profile to add:\n%s", gaps)
	}
	for _, tc := range []struct {
		overlay string
		want    bool
	}{
		{overlay, true},
		{strings.Replace(overlay, "when: a doctor reads another doctor's booking", "when: the caller is a patient", 1), false},
	} {
		p, err := contract.BuildPlanWith([]string{"shrt.flat.v1.ScheduleService/GetBooking"}, libraryFrom(t, tc.overlay), catalogtest.Flat(), "get",
			contract.PlanOptions{Auth: true, Profiles: []string{"doctor"}})
		if err != nil {
			t.Fatal(err)
		}
		probe, found := p.Chain.Step("get_booking_as_another_doctor")
		if found != tc.want {
			t.Fatalf("probe planned %v, want %v: the booking belongs to create_doctor, a doctor the plan made, so the "+
				"doctor profile reading it is another doctor reading it:\n%s", found, tc.want, strings.Join(p.Notes, "\n"))
		}
		if !found {
			continue
		}
		code := ""
		for _, e := range probe.Expect {
			if e.Path == "result.code" {
				code, _ = e.Equals.(string)
			}
		}
		if probe.Auth != "doctor" || code != "PERMISSION_DENIED" {
			t.Fatalf("%s must run as doctor and expect PERMISSION_DENIED: auth %q, %+v", probe.ID, probe.Auth, probe.Expect)
		}
	}
}

func TestPlanDoesNotRepeatAsAProfileWhatTheContractRefusesThatProfileOnAnothersRecord(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatStatesOverlay, `        summary: reads one booking with its status
        required: [booking_id]`, `        summary: reads one booking with its status
        required: [booking_id]
        failures:
            - reason: PERMISSION_DENIED
              when: a doctor reads another doctor's booking`, 1)
	p, err := contract.BuildPlanWith([]string{"shrt.flat.v1.ScheduleService/GetBooking"}, libraryFrom(t, overlay), catalogtest.Flat(), "get",
		contract.PlanOptions{Auth: true, Profiles: []string{"doctor"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, found := p.Chain.Step("get_booking_as_another_doctor"); !found {
		t.Fatalf("the ownership probe is planned:\n%s", strings.Join(p.Notes, "\n"))
	}
	for _, st := range p.Chain.Steps {
		if st.Auth == "doctor" && st.ID != "get_booking_as_another_doctor" {
			t.Fatalf("%s runs as doctor on the booking of the doctor the plan made, which the contract refuses, so it cannot "+
				"also expect the read the default profile gets", st.ID)
		}
	}
}

package contract_test

import (
	"fmt"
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

func TestPlanRefusesAnotherOwnersItemInABatchOnTheItemsOwnResult(t *testing.T) {
	path, ok, item := chain.EnvelopePath(), chain.EnvelopeOK(), chain.ItemEnvelope()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	chain.ApplyItemEnvelope("items[].result.code")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok); chain.ApplyItemEnvelope(item) })
	overlay := flatStatesOverlay + `    shrt.flat.v1.ScheduleService/CancelMany:
        summary: cancels several bookings, each with its own items[].result
        required: [booking_ids]
        fields:
            booking_ids:
                from: shrt.flat.v1.ScheduleService/Book->booking_id
        failures:
            - reason: PERMISSION_DENIED
              when: a doctor cancels another doctor's booking
`
	p, err := contract.BuildPlanWith([]string{"shrt.flat.v1.ScheduleService/CancelMany"}, libraryFrom(t, overlay), catalogtest.Flat(), "many",
		contract.PlanOptions{Auth: true, Profiles: []string{"doctor"}})
	if err != nil {
		t.Fatal(err)
	}
	probe, found := p.Chain.Step("cancel_many_as_another_doctor")
	if !found {
		t.Fatalf("no ownership probe:\n%s", strings.Join(p.Notes, "\n"))
	}
	got := map[string]string{}
	for _, e := range probe.Expect {
		got[e.Path] = fmt.Sprint(e.Equals)
	}
	if got["result.code"] != "SUCCESS" || got["items.0.result.code"] != "PERMISSION_DENIED" {
		t.Fatalf("each item of CancelMany carries its own result, so the batch answers SUCCESS and refuses the item: %+v", probe.Expect)
	}
	for _, st := range p.Chain.Steps {
		if st.Auth == "doctor" && st.ID != probe.ID {
			t.Fatalf("%s repeats the batch as doctor on another doctor's booking, which the probe expects refused", st.ID)
		}
	}
}

func TestPlanReadsAnOwnedRecordAsItsOwnOwnerBesideAnotherOwner(t *testing.T) {
	path, ok := chain.EnvelopePath(), chain.EnvelopeOK()
	contract.ApplyConventions(nil, "result.code", "SUCCESS")
	t.Cleanup(func() { contract.ApplyConventions(nil, path, ok) })
	overlay := strings.Replace(flatStatesOverlay, `        summary: reads one booking with its status
        required: [booking_id]`, `        summary: reads one booking with its status; a doctor only bookings of their own slots
        requires_role: [staff, doctor]
        required: [booking_id]
        exports:
            booking: the booking with its status
        failures:
            - reason: PERMISSION_DENIED
              when: a doctor reads another doctor's booking`, 1)
	login := map[string]contract.ProfileLogin{"doctor": {Call: "shrt.flat.v1.ScheduleService/DoctorLogin", TokenPath: "access_token"}}
	bodies := map[string]map[string]any{"doctor": {"full_name": "${env.DOCTOR}"}}
	plan := func(opts contract.PlanOptions) *contract.Plan {
		p, err := contract.BuildPlanWith([]string{"shrt.flat.v1.ScheduleService/GetBooking"}, libraryFrom(t, overlay), catalogtest.Flat(), "get", opts)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := plan(contract.PlanOptions{Auth: true, Profiles: []string{"doctor"}, ProfileBodies: bodies, ProfileLogins: login})
	in, found := p.Chain.Step("doctor_login_as_owner")
	if !found {
		t.Fatalf("the doctor the plan made logs in with what it was made with:\n%s", strings.Join(p.Notes, "\n"))
	}
	if name, _ := in.Body["full_name"].(string); !in.SkipAuth || !strings.HasPrefix(name, "${steps.create_doctor") || !strings.HasSuffix(name, ".request.full_name}") {
		t.Fatalf("the login sends the full_name create_doctor sent, with no token: skip_auth %v, %v", in.SkipAuth, in.Body)
	}
	own, found := p.Chain.Step("get_booking_as_own_doctor")
	if !found {
		t.Fatalf("the booking is read as its own doctor too:\n%s", strings.Join(p.Notes, "\n"))
	}
	code := ""
	for _, e := range own.Expect {
		if e.Path == "result.code" {
			code = fmt.Sprint(e.Equals)
		}
	}
	for _, e := range own.Expect {
		if text, ok := e.Equals.(string); ok && strings.HasPrefix(text, "${") && !strings.Contains(fmt.Sprint(own.Body), strings.SplitN(text, ".", 2)[0]) {
			t.Fatalf("%s asserts %s, which is not about the record it reads (%v)", own.ID, text, own.Body)
		}
	}
	if own.AuthToken != "${doctor_login_as_owner.access_token}" || own.Auth != "" || code != "SUCCESS" {
		t.Fatalf("%s sends the owner's token and expects success: token %q, auth %q, %+v", own.ID, own.AuthToken, own.Auth, own.Expect)
	}
	if _, found := plan(contract.PlanOptions{Auth: true, Profiles: []string{"doctor"}, ProfileBodies: bodies}).Chain.Step("get_booking_as_own_doctor"); found {
		t.Fatal("with no login call known for the profile, nothing logs in as the owner")
	}
	overlay = strings.Replace(overlay, "        exports:\n            booking: the booking with its status\n", "", 1)
	bare := plan(contract.PlanOptions{Auth: true, Profiles: []string{"doctor"}, ProfileBodies: bodies, ProfileLogins: login})
	for _, id := range []string{"get_booking_as_own_doctor", "doctor_login_as_owner"} {
		if _, found := bare.Chain.Step(id); found {
			t.Fatalf("with nothing declared but the verdict, %s would check only that, so it is not planned", id)
		}
	}
}

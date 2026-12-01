package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
)

func TestContractLintBlamesOnlyTheOverlayWithTheBadEffect(t *testing.T) {
	dir := shopWorkspace(t, shopConfig)
	writeFile(t, filepath.Join(dir, ".shrt", "descriptor.binpb"), string(catalogtest.FlatDescriptor()))
	writeFile(t, filepath.Join(dir, ".shrt", "contracts", "reads.yaml"), `apiVersion: shrt/contract/v1
domain: reads
rpcs:
    shrt.flat.v1.ScheduleService/GetSlot:
        summary: reads one slot
        required: [slot_id]
        fields:
            slot_id:
                from: shrt.flat.v1.ScheduleService/OpenSlot->slot_id
        status: draft
    shrt.flat.v1.ScheduleService/Hold:
        summary: holds places of a slot
        required: [slot_id]
        fields:
            slot_id:
                from: shrt.flat.v1.ScheduleService/OpenSlot->slot_id
        effects:
            held: {increase: counts}
        status: draft
`)
	writeFile(t, filepath.Join(dir, ".shrt", "contracts", "opens.yaml"), `apiVersion: shrt/contract/v1
domain: opens
rpcs:
    shrt.flat.v1.ScheduleService/OpenSlot:
        summary: opens a slot with nothing held
        required: [doctor_id]
        effects:
            held: zero
        status: draft
`)
	t.Chdir(dir)
	var err error
	out := captureStdout(t, func() { err = contractLint(nil) })
	if err == nil || !strings.Contains(out, "Hold") || strings.Contains(out, "OpenSlot") {
		t.Fatalf("Hold's bad effect is the one problem; OpenSlot's held: zero is read back by GetSlot, in the overlay "+
			"Hold's problem must not drop: %v\n%s", err, out)
	}
}

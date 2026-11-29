package contract

import (
	"os"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
)

func FuzzPlanningFromAContractNeverPanics(f *testing.F) {
	for _, path := range []string{"testdata/shopdemo/contracts/orders.yaml", "testdata/shopdemo/contracts/catalog.yaml"} {
		if raw, err := os.ReadFile(path); err == nil {
			f.Add(raw)
		}
	}
	cat := catalogtest.Shop()
	f.Fuzz(func(t *testing.T, raw []byte) {
		o, err := LoadOverlayBytes("fuzz.yaml", raw)
		if err != nil {
			return
		}
		lib := NewLibrary([]*Overlay{o})
		_ = LintLibrary(lib, cat)
		for _, rpc := range lib.RPCs() {
			if _, err := cat.Lookup(rpc); err != nil {
				continue
			}
			_, _ = BuildPlanWith([]string{rpc}, lib, cat, "fuzz", PlanOptions{Auth: true, Profiles: []string{"clerk"}})
		}
	})
}

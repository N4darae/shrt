package chain

import (
	"os"
	"testing"

	"github.com/N4darae/shrt/catalog/catalogtest"
)

func FuzzLoadingAChainNeverPanics(f *testing.F) {
	if raw, err := os.ReadFile("../agentkit/templates/chain.example.yaml"); err == nil {
		f.Add(raw)
	}
	f.Add([]byte("name: x\nsteps:\n  - id: a\n    call: S/M\n    body: {a: ${b.c}}\n    expect:\n      - {path: x, equals: 1}\n"))
	cat := catalogtest.Shop()
	f.Fuzz(func(t *testing.T, raw []byte) {
		c, err := loadBytes(raw, "fuzz.yaml")
		if err != nil {
			return
		}
		_ = Lint(c, cat)
		_, _ = ExternalInputs(c)
		_ = c.Digest()
	})
}

package chain_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/N4darae/shrt/chain"
)

func TestLoadFileRefuses(t *testing.T) {
	head := "apiVersion: shrt/v1\nname: f\nsteps:\n  - id: a\n"
	for body, want := range map[string]string{
		head + "    call: X/Y\n    allow_failure: true\n":                                        "allow_failure",
		head + "    call: X/Y\n    expect:\n      - path: error.code\n        one_of: [OK, x]\n": "one_of",
		head + "    body: {sku: ${uuid}}\n    call: X/Y\n":                                       "line 5: quote",
		head + "    body: {a: 1,\n      b: [x-${vars.tag}]}\n    call: X/Y\n":                    "line 6: quote",
		head + "    body: {a: 1\n    call: X/Y\n":                                                "",
		head + "    call: X/Y\n  -\n":                                                            "step 2 is empty",
	} {
		path := filepath.Join(t.TempDir(), "f.yaml")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := chain.LoadFile(path)
		if err == nil || !strings.Contains(err.Error(), want) || (want == "" && strings.Contains(err.Error(), "quote a ${")) {
			t.Errorf("want %q in the load error, got %v for\n%s", want, err, body)
		}
	}
	for _, name := range []string{"orders.v2", "Checkout", "two words", "-x"} {
		c := &chain.Chain{Name: name, Steps: []*chain.Step{{ID: "a", Call: "ThingService/Create"}}}
		if err := c.Normalize(); err == nil || !strings.Contains(err.Error(), "lowercase letters") {
			t.Errorf("chain name %q names its run and safe spot files only after a rewrite, so it must be refused, got %v", name, err)
		}
	}
	dup := &chain.Chain{Name: "t", Steps: []*chain.Step{{ID: "a", Call: "ThingService/Create"}, {ID: "a", Call: "ThingService/Fetch"}}}
	if err := dup.Normalize(); err == nil {
		t.Error("duplicate step ids must be rejected")
	}
}

func TestAnUnquotedDateIsTheTextWrittenAndALeadingZeroNumberIsRefused(t *testing.T) {
	head := "apiVersion: shrt/v1\nname: f\nsteps:\n  - id: a\n    call: X/Y\n"
	path := filepath.Join(t.TempDir(), "f.yaml")
	write := func(body string) {
		if err := os.WriteFile(path, []byte(head+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("    body: {day: 2026-01-01, at: 2026-01-01T10:00:00Z, qty: 10, hex: 0x10}\n    expect:\n      - path: day\n        equals: 2026-01-01\n")
	c, err := chain.LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := c.Steps[0].Body
	if body["day"] != "2026-01-01" || body["at"] != "2026-01-01T10:00:00Z" || body["qty"] != 10 || body["hex"] != 16 || c.Steps[0].Expect[0].Equals != "2026-01-01" {
		t.Errorf("a date is sent and compared as written, numbers stay numbers: %#v %#v", body, c.Steps[0].Expect[0].Equals)
	}
	for body, want := range map[string]string{
		"    body: {qty: 010}\n":                                     "line 6: 010 reads as the number 8",
		"    expect:\n      - path: zip\n        not_equal: 02134\n": "line 8: 02134 reads as the number 1116",
		"    expect:\n      - path: zip\n        equals: 089\n":      `quote it ("089")`,
	} {
		write(body)
		if _, err := chain.LoadFile(path); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q in the load error, got %v for\n%s", want, err, body)
		}
	}
}

func TestLoadDirPartialKeepsGoodChainsWhenOneIsBroken(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"alpha.yaml":  "apiVersion: shrt/v1\nname: alpha\nsteps:\n  - id: a\n    call: ThingService/Create\n",
		"beta.yaml":   "apiVersion: shrt/v1\nname: beta\nsteps:\n  - id: a\n    call: ThingService/Create\n",
		"broken.yaml": "apiVersion: shrt/v1\nname: broken\nsteps:\n  - id: dup\n    call: X/Y\n  - id: dup\n    call: X/Z\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	chains, broken, err := chain.LoadDirPartial(dir)
	if err != nil || len(chains) != 2 || len(broken) != 1 {
		t.Fatalf("want 2 chains and 1 failure, got %d %d %v", len(chains), len(broken), err)
	}
}

func TestAnUppercaseExtensionIsFoundEverywhereAndRefusedWithItsRename(t *testing.T) {
	dir := t.TempDir()
	body := "apiVersion: shrt/v1\nsteps:\n  - id: a\n    call: ThingService/Create\n"
	if err := os.WriteFile(filepath.Join(dir, "red-flow.YAML"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, broken, _ := chain.LoadDirPartial(dir); len(broken) != 1 || !strings.Contains(broken[0].Error(), "rename it to red-flow.yaml") {
		t.Errorf("listing: want one rename error, got %v", broken)
	}
	if _, err := chain.Resolve(dir, "red-flow"); err == nil || !strings.Contains(err.Error(), "rename it to red-flow.yaml") {
		t.Errorf("by name: want the rename error, not a missing chain, got %v", err)
	}
}

func TestAVarReadOnlyInAHeaderIsOneTheChainReads(t *testing.T) {
	c := &chain.Chain{Name: "hdr", Steps: []*chain.Step{{ID: "fetch", Call: "ThingService/Fetch", Body: map[string]any{"id": "t-1"},
		Headers: map[string]string{"X-Tenant": "${vars.tenant}"}}}}
	if err := c.Normalize(); err != nil {
		t.Fatal(err)
	}
	if unused := c.UnusedVarNames(map[string]any{"tenant": "acme"}); len(unused) > 0 {
		t.Fatalf("-var tenant feeds the X-Tenant header, so it is not unused: %v", unused)
	}
}

func TestPreflightRefusesAnExpectationThatCannotResolve(t *testing.T) {
	c := &chain.Chain{Name: "typo", Steps: []*chain.Step{
		{ID: "create", Call: "ThingService/Create", Body: map[string]any{"name": "widget"}},
		{ID: "fetch", Call: "ThingService/Fetch", Body: map[string]any{"id": "${create.id}"}, Expect: []chain.Expectation{
			{Path: "name", Equals: "${craete.name}"},
			{Path: "id", Equals: "${fetch.request.id}"},
			{Path: "kind", Equals: "${env.SHRT_PREFLIGHT_NEVER_SET}"},
		}},
	}}
	if err := c.Normalize(); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(c.PreflightProblems(), "\n")
	for _, want := range []string{`expect on name: ${craete.name}`, "SHRT_PREFLIGHT_NEVER_SET is not set"} {
		if !strings.Contains(got, want) {
			t.Errorf("want %q before anything is sent, got:\n%s", want, got)
		}
	}
	if strings.Contains(got, "fetch.request") {
		t.Errorf("a step's own request resolves, so it is no preflight problem:\n%s", got)
	}
}

package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestEveryKeyAndFieldIsDocumented(t *testing.T) {
	out, err := render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if strings.Contains(string(out), "UNDOCUMENTED") {
		t.Fatalf("GRAMMAR.md would ship an undocumented row")
	}
}

func TestRenderFailsOnAnUndocumentedField(t *testing.T) {
	const key = "StepRecord.body_refs"
	saved, had := notes[key]
	delete(notes, key)
	t.Cleanup(func() {
		if had {
			notes[key] = saved
		}
	})
	if _, err := render(); err == nil || !strings.Contains(err.Error(), key) {
		t.Fatalf("render must refuse a field with no note, naming %s: got %v", key, err)
	}
}

func TestTheReferencesSectionSaysWhichSpellingToWrite(t *testing.T) {
	out, err := render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	_, refs, _ := strings.Cut(string(out), "## 2. References")
	refs, _, _ = strings.Cut(refs, "## 3.")
	for _, want := range []string{"write `${<step>.<path>}`", "write `${steps.<step>.request.<field>}`", "`contract plan` and `chain new`",
		"Also accepted, for chains already written so: `${steps.create_deal.response.id_deal}`"} {
		if !strings.Contains(refs, want) {
			t.Errorf("GRAMMAR §2 must recommend the form shrt writes, %q:\n%s", want, refs)
		}
	}
}

func TestTheCommittedGrammarIsWhatItsNotesRender(t *testing.T) {
	t.Chdir("..")
	out, err := render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	have, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(have, out) {
		t.Fatal("docs/agent/GRAMMAR.md differs from what distill/main.go renders: edit the notes there and run go run ./distill")
	}
}

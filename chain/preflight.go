package chain

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/N4darae/shrt/catalog"
)

func (c *Chain) PreflightProblems() []string {
	out := []string{}
	known := map[string]bool{}
	knownExports := map[string]bool{}
	idx := newRefIndex(c)
	for i, s := range c.Steps {
		if s == nil {
			continue
		}
		type use struct{ ref, where string }
		uses := []use{}
		for _, ref := range collectRefs(s.Body) {
			uses = append(uses, use{ref, ""})
		}
		for _, name := range sortedHeaderNames(s.Headers) {
			for _, ref := range collectRefs([]any{s.Headers[name]}) {
				uses = append(uses, use{ref, " header " + name})
			}
		}
		for _, ref := range collectRefs(s.AuthToken) {
			uses = append(uses, use{ref, " auth_token"})
		}
		for _, e := range s.Expect {
			for _, ref := range collectRefs(e.Operands()) {
				uses = append(uses, use{ref, " expect on " + e.Path})
			}
		}
		for _, k := range c.KeptRed {
			if k.Step == s.ID && k.Got != nil {
				for _, ref := range collectRefs(*k.Got) {
					uses = append(uses, use{ref, " expect on " + k.Path + " (kept_red got)"})
				}
			}
		}
		for _, u := range uses {
			ref := u.ref
			r := ParseRef(ref)
			if _, own := ownStepProblem(s.ID, r, knownExports); own && strings.HasPrefix(u.where, " expect") {
				continue
			}
			if r.Kind == RefEnv {
				if _, set := os.LookupEnv(r.Rest); !set {
					out = append(out, fmt.Sprintf("step %q (step %d)%s reads ${%s}, and env %s is not set", s.ID, i+1, u.where, ref, r.Rest))
				}
				continue
			}
			if why := referenceProblem(r, known, knownExports, idx); why != "" {
				out = append(out, fmt.Sprintf("step %q (step %d)%s: ${%s} %s", s.ID, i+1, u.where, ref, why))
			}
		}
		known[s.ID] = true
		for name := range s.Export {
			knownExports[name] = true
		}
	}
	return out
}

func sortedHeaderNames(h map[string]string) []string {
	out := make([]string, 0, len(h))
	for name := range h {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func (c *Chain) ResponseRefProblems(cat *catalog.Catalog) []string {
	out := []string{}
	if cat == nil {
		return out
	}
	responses := map[string]*catalog.Method{}
	exports := map[string]exportOrigin{}
	for i, s := range c.Steps {
		if s == nil {
			continue
		}
		m, err := cat.Lookup(s.Call)
		if err == nil {
			never, _ := refTypeProblems(s, m, responses, exports)
			for _, why := range never {
				out = append(out, fmt.Sprintf("step %q (step %d): %s", s.ID, i+1, why))
			}
		}
		refs := append(append(collectRefs(s.Body), collectRefs(headerValues(s.Headers))...), collectRefs(s.AuthToken)...)
		for _, e := range s.Expect {
			refs = append(refs, e.References()...)
		}
		for _, ref := range refs {
			if why, bad := responseRefProblem(ParseRef(ref), responses); bad {
				out = append(out, fmt.Sprintf("step %q (step %d): ${%s} %s", s.ID, i+1, ref, why))
			}
		}
		if err == nil {
			responses[s.ID] = m
		}
		noteExports(s, exports)
	}
	return out
}

func (c *Chain) RefTypeMismatches(cat *catalog.Catalog, index int) []string {
	if cat == nil || index < 0 || index >= len(c.Steps) {
		return nil
	}
	responses := map[string]*catalog.Method{}
	exports := map[string]exportOrigin{}
	for i, s := range c.Steps {
		if s == nil {
			continue
		}
		m, err := cat.Lookup(s.Call)
		if i == index {
			if err != nil {
				return nil
			}
			never, maybe := refTypeProblems(s, m, responses, exports)
			return append(never, maybe...)
		}
		if err == nil {
			responses[s.ID] = m
		}
		noteExports(s, exports)
	}
	return nil
}

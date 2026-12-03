package contract

import (
	"fmt"
	"strings"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/namecase"
)

type ProfileLogin struct {
	Call      string
	TokenPath string
}

func (p *Plan) ownRecordProbe(lib *Library, st *chain.Step, m *catalog.Method, prof string) ([]*chain.Step, string) {
	if !chain.IsReadOnlyCall(st.Call) {
		return nil, ""
	}
	login, ok := p.opts.ProfileLogins[prof]
	if !ok {
		return nil, ""
	}
	lm, err := p.cat.Lookup(login.Call)
	sent := p.opts.ProfileBodies[prof]
	if err != nil || len(sent) == 0 {
		return nil, ""
	}
	_, ownerID := p.ownedByAnother(lib, st, prof)
	owner := p.stepByID(ownerID)
	if owner == nil {
		return nil, ""
	}
	body := map[string]any{}
	for _, key := range sortedKeysOf(sent) {
		k, ok := namecase.LookupKey(owner.Body, key)
		if !ok {
			p.note("step %s: profile %s logs in with %s, which %s does not send, so nothing shows %s may call it on its own record",
				st.ID, prof, key, owner.ID, prof)
			return nil, ""
		}
		body[key] = "${steps." + owner.ID + ".request." + k + "}"
	}
	words := strings.Join(namecase.Words(prof), "_")
	who := strings.Join(namecase.Words(prof), " ")
	in := &chain.Step{
		ID:          p.freeStepID(words + "_login_as_owner"),
		Description: fmt.Sprintf("%s logs in as the %s the chain made, with what it sent when it made it.", shortRPC(lm.FullName), who),
		Call:        lm.FullName,
		SkipAuth:    true,
		Body:        body,
		Expect:      append(SuccessExpectation(lm), chain.Expectation{Path: login.TokenPath, NotEmpty: true}),
	}
	own := copyStep(st, p.freeStepID(st.ID+"_as_own_"+words))
	own.Export, own.Auth, own.SkipAuth = nil, "", false
	own.AuthToken = "${" + in.ID + "." + login.TokenPath + "}"
	own.Expect = SuccessExpectation(m)
	for _, e := range st.Expect {
		if idEcho(e) {
			own.Expect = append(own.Expect, e.MapOperands(cloneBody))
		}
	}
	if p.ownReads == nil {
		p.ownReads = map[string]string{}
	}
	p.ownReads[own.ID] = in.ID
	own.Description = fmt.Sprintf("as the %s %s logged in as, on that %s's own record: answered as %s was.", who, in.ID, who, st.ID)
	return []*chain.Step{in, own}, fmt.Sprintf("%s logs in as the %s %s made and %s repeats it on that %s's own record, expecting success, "+
		"so an ownership check that refuses every %s fails", in.ID, who, owner.ID, own.ID, who, who)
}

func idEcho(e chain.Expectation) bool {
	segs := chain.SplitPath(e.Path)
	if text, ok := e.Equals.(string); ok {
		return wholeReference(text) && len(segs) > 0 && IsEntityIDField(segs[len(segs)-1])
	}
	held, ok := e.Includes.(map[string]any)
	if !ok || len(held) == 0 {
		return false
	}
	for k, v := range held {
		if text, ok := v.(string); !ok || !wholeReference(text) || !IsEntityIDField(k) {
			return false
		}
	}
	return true
}

func (p *Plan) trimOwnReads() {
	drop := map[string]bool{}
	for _, st := range p.Chain.Steps {
		login, ok := p.ownReads[st.ID]
		if !ok {
			continue
		}
		named := referencedSteps(st.Body)
		kept, asserted := []chain.Expectation{}, false
		for _, e := range st.Expect {
			refs := referencedSteps([]any{e.Equals, e.Includes})
			if len(refs) == 0 {
				kept = append(kept, e)
				continue
			}
			mine := true
			for _, r := range refs {
				mine = mine && p.descendsFrom(r, named)
			}
			if mine {
				kept, asserted = append(kept, e), true
			}
		}
		if !asserted {
			drop[st.ID], drop[login] = true, true
			p.note("step %s is not planned: nothing %s asserts is about a record its owner made, so it would check only the verdict", st.ID, st.ID)
			continue
		}
		st.Expect = kept
	}
	if len(drop) == 0 {
		return
	}
	steps := p.Chain.Steps[:0]
	for _, st := range p.Chain.Steps {
		if !drop[st.ID] {
			steps = append(steps, st)
		}
	}
	p.Chain.Steps = steps
}

func (p *Plan) descendsFrom(id string, roots []string) bool {
	seen := map[string]bool{}
	queue := []string{id}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if seen[cur] {
			continue
		}
		seen[cur] = true
		for _, r := range roots {
			if r == cur {
				return true
			}
		}
		if st := p.stepByID(cur); st != nil {
			queue = append(queue, referencedSteps(st.Body)...)
		}
	}
	return false
}

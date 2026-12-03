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
		segs := chain.SplitPath(e.Path)
		if text, ok := e.Equals.(string); ok && wholeReference(text) && len(segs) > 0 && IsEntityIDField(segs[len(segs)-1]) {
			own.Expect = append(own.Expect, e)
		}
	}
	own.Description = fmt.Sprintf("as the %s %s logged in as, on that %s's own record: answered as %s was.", who, in.ID, who, st.ID)
	return []*chain.Step{in, own}, fmt.Sprintf("%s logs in as the %s %s made and %s repeats it on that %s's own record, expecting success, "+
		"so an ownership check that refuses every %s fails", in.ID, who, owner.ID, own.ID, who, who)
}

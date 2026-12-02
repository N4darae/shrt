package contract

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/namecase"
)

func (p *Plan) assertRestores(lib *Library) {
	for _, st := range append([]*chain.Step{}, p.Chain.Steps...) {
		if !p.isTargetStep(st.ID) || chain.IsReadOnlyCall(st.Call) || effectOutcome(st) != outcomeSuccess {
			continue
		}
		c, ok := lib.Get(canonicalCall(p.cat, st.Call))
		if !ok {
			continue
		}
		from := map[string]string{}
		effects := Effects{}
		for field, e := range c.Effects {
			effects[field], from[field] = e, canonicalCall(p.cat, st.Call)
		}
		if rpc, ac := p.actsAs(lib, st.Call, c); ac != nil {
			for field, e := range ac.Effects {
				if effects[field] == nil {
					effects[field], from[field] = e, rpc
				}
			}
		}
		for _, field := range sortedRuleKeys(effects) {
			e := effects[field]
			if e == nil || e.Restore == "" || p.met[[2]string{st.Call, field}] {
				continue
			}
			if p.assertRestore(lib, st, c, from[field], field, e.Restore) {
				p.met[[2]string{st.Call, field}] = true
			}
		}
	}
}

func (p *Plan) assertRestore(lib *Library, st *chain.Step, c *RPCContract, src, field, restore string) bool {
	record, state, noun := p.restoredRecord(lib, st, c, src, restore)
	if record == nil {
		return false
	}
	var level entityRead
	name := ""
	for _, en := range p.entitiesOf(lib, st) {
		if en.producer == record || !readsStep(record, en.producer.ID) {
			continue
		}
		for _, s := range en.scalars {
			if namecase.Equal(s, field) && name == "" {
				level, name = en, s
			}
		}
	}
	if name == "" {
		return false
	}
	between := false
	for _, s := range p.Chain.Steps {
		if s == record {
			between = true
			continue
		}
		if s == st {
			break
		}
		if between && !chain.IsReadOnlyCall(s.Call) && (readsStep(s, level.producer.ID) || readsStep(s, record.ID)) {
			return false
		}
	}
	path := level.carrier + "." + name
	base := defaultID(level.reader.Name)
	before := p.levelRead(level, p.freeStepID(base+"_before_"+record.ID))
	before.Description = fmt.Sprintf("the %s before %s takes from its %s.", level.carrier, record.ID, name)
	p.insertBefore(record.ID, before)
	after := p.levelRead(level, p.freeStepID(base+"_after_"+st.ID))
	after.Expect = append(after.Expect, chain.Expectation{Path: path, Equals: "${" + before.ID + "." + path + "}"})
	after.Description = fmt.Sprintf("the %s after %s has its %s back as read in %s, since the contract says %s gives back what %s took.",
		level.carrier, st.ID, name, before.ID, shortRPC(st.Call), record.ID)
	p.insertAfter(st.ID, after)
	whose := "its contract says"
	if src != canonicalCall(p.cat, st.Call) {
		whose = fmt.Sprintf("its contract says it acts as %s, whose contract says", shortRPC(src))
	}
	p.note("step %s: %s effects: {%s: {restore: %s}}, and the %s %s made is %s when it runs, so %s reads %s before %s took from it "+
		"and %s asserts it is back after %s: a %s that keeps what was taken fails", st.ID, whose, field, restore, noun, record.ID, state,
		before.ID, path, record.ID, after.ID, st.ID, shortRPC(st.Call))
	return true
}

func (p *Plan) levelRead(en entityRead, id string) *chain.Step {
	body := catalog.ScaffoldWith(en.reader.Input(), catalog.ScaffoldOptions{})
	setBodyPath(body, en.field, "${"+en.producer.ID+"."+en.idPath+"}")
	read := &chain.Step{ID: id, Call: en.reader.FullName, Auth: en.contract.Auth, Body: body, Expect: SuccessExpectation(en.reader)}
	p.assertEcho(read)
	return read
}

func (p *Plan) restoredRecord(lib *Library, st *chain.Step, c *RPCContract, src, restore string) (*chain.Step, string, string) {
	for _, e := range append(p.entityStates(lib, st, c), p.flatEntityStates(lib, st, c)...) {
		values := e.state.EnumValues[1:]
		short := enumShort(e.state.EnumValues)
		want := ""
		for _, v := range values {
			if SameState(restore, v) {
				want = v
			}
		}
		if want == "" {
			continue
		}
		refused := map[string]bool{}
		for _, f := range lib.AllFailures(src) {
			if probeable(f) {
				for _, v := range statesOf(f, values, short, e.carrier) {
					refused[v] = true
				}
			}
		}
		only := !refused[want]
		for _, v := range values {
			only = only && (v == want || refused[v])
		}
		initial := ""
		if pc, ok := lib.Get(e.producer.Call); ok {
			initial = stateIn([]string{pc.Exports[e.carrier], pc.Exports[e.idPath], pc.Summary}, values, short)
		}
		if only || initial == want && !refused[want] {
			return e.producer, short[want], e.carrier
		}
	}
	return nil, "", ""
}

var actsAsText = regexp.MustCompile(`\bas\s+([A-Z][A-Za-z0-9]*)\s+(?:would|does)\b`)

func (p *Plan) actsAs(lib *Library, rpc string, c *RPCContract) (string, *RPCContract) {
	return actsAsIn(lib, p.cat, rpc, c)
}

func EffectsActingAs(lib *Library, cat *catalog.Catalog, rpc string) Effects {
	c, ok := lib.Get(canonicalCall(cat, rpc))
	if !ok {
		return nil
	}
	_, ac := actsAsIn(lib, cat, rpc, c)
	if ac == nil || len(ac.Effects) == 0 {
		return c.Effects
	}
	out := Effects{}
	for field, e := range ac.Effects {
		out[field] = e
	}
	for field, e := range c.Effects {
		out[field] = e
	}
	return out
}

func actsAsIn(lib *Library, cat *catalog.Catalog, rpc string, c *RPCContract) (string, *RPCContract) {
	m := actsAsText.FindStringSubmatch(c.Summary)
	if m == nil {
		return "", nil
	}
	own := canonicalCall(cat, rpc)
	service := own[:strings.LastIndex(own, "/")+1]
	rpcs := lib.RPCs()
	sort.Strings(rpcs)
	found := ""
	for _, r := range rpcs {
		full := canonicalCall(cat, r)
		if shortRPC(full) != m[1] || full == own {
			continue
		}
		if found == "" || strings.HasPrefix(full, service) {
			found = full
		}
	}
	if found == "" {
		return "", nil
	}
	ac, ok := lib.Get(found)
	if !ok {
		return "", nil
	}
	return found, ac
}

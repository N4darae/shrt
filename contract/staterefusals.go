package contract

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/namecase"
)

type stateEntity struct {
	field    string
	producer *chain.Step
	idPath   string
	carrier  string
	itemMsg  string
	idField  string
	state    *catalog.Field
	via      string
	flat     bool
}

func (p *Plan) entityStates(lib *Library, st *chain.Step, c *RPCContract) []stateEntity {
	out := []stateEntity{}
	for _, name := range sortedFieldNames(c.Fields) {
		f := c.Fields[name]
		if f == nil || f.From == "" || strings.Contains(name, ".") {
			continue
		}
		ref, err := ParseRef(f.From)
		if err != nil {
			continue
		}
		key, ok := namecase.LookupKey(st.Body, name)
		if !ok {
			continue
		}
		text, _ := st.Body[key].(string)
		src, isRef := refSource(text)
		if !isRef {
			continue
		}
		prod := p.stepByID(src)
		if prod == nil || chain.IsReadOnlyCall(prod.Call) || canonicalCall(p.cat, prod.Call) != canonicalCall(p.cat, ref.RPC) {
			continue
		}
		pm, err := p.cat.Lookup(prod.Call)
		if err != nil {
			continue
		}
		segs := chain.SplitPath(ref.Path)
		if len(segs) != 2 {
			continue
		}
		for _, fd := range catalog.DescribeMessage(pm.Output()).Fields {
			if fd.Name != segs[0] || fd.Kind != "message" || fd.Repeated {
				continue
			}
			for _, sf := range fd.Fields {
				if len(sf.EnumValues) > 1 && !sf.Repeated {
					out = append(out, stateEntity{field: key, producer: prod, idPath: ref.Path, carrier: fd.Name, itemMsg: fd.Message, idField: segs[1], state: sf})
					break
				}
			}
		}
	}
	return out
}

func (p *Plan) flatEntityStates(lib *Library, st *chain.Step, c *RPCContract) []stateEntity {
	out := []stateEntity{}
	for _, name := range sortedFieldNames(c.Fields) {
		f := c.Fields[name]
		if f == nil || f.From == "" || strings.Contains(name, ".") {
			continue
		}
		ref, err := ParseRef(f.From)
		if err != nil || strings.Contains(ref.Path, ".") {
			continue
		}
		key, ok := namecase.LookupKey(st.Body, name)
		if !ok {
			continue
		}
		text, _ := st.Body[key].(string)
		if one, ok := st.Body[key].([]any); ok && len(one) == 1 {
			text, _ = one[0].(string)
		}
		src, isRef := refSource(text)
		if !isRef {
			continue
		}
		prod := p.stepByID(src)
		if prod == nil || chain.IsReadOnlyCall(prod.Call) || canonicalCall(p.cat, prod.Call) != canonicalCall(p.cat, ref.RPC) {
			continue
		}
		pm, err := p.cat.Lookup(prod.Call)
		if err != nil || !answersID(pm, ref.Path) {
			continue
		}
		er, ok := p.readerFor(lib, prod, ref.Path)
		if !ok {
			continue
		}
		for _, fd := range catalog.DescribeMessage(er.reader.Output()).Fields {
			if fd.Name != er.carrier {
				continue
			}
			for _, sf := range fd.Fields {
				if len(sf.EnumValues) > 1 && !sf.Repeated {
					out = append(out, stateEntity{field: key, producer: prod, idPath: ref.Path, carrier: fd.Name, itemMsg: fd.Message, idField: ref.Path, state: sf, flat: true})
					break
				}
			}
		}
	}
	return out
}

func failureState(f Failure, values []string, short map[string]string) string {
	if states := failureStates(f, values, short); len(states) > 0 {
		return states[0]
	}
	return ""
}

func statesOf(f Failure, values []string, short map[string]string, noun string) []string {
	words := strings.Join(namecase.Words(noun), `\s+`)
	if words == "" {
		return failureStates(f, values, short)
	}
	listed := regexp.MustCompile(`(?i)\b` + words + `\s+(?:is|are|was|were|has\s+been|becomes|remains)\s+(not\s+)?(?:already\s+)?(?:in\s+)?([A-Za-z_]+(?:\s*(?:,\s*or|,|or|and)\s*[A-Za-z_]+)*)`)
	named, negated := map[string]bool{}, map[string]bool{}
	isState := map[string]bool{}
	for _, v := range values {
		isState[strings.ToUpper(short[v])], isState[strings.ToUpper(v)] = true, true
	}
	for _, m := range listed.FindAllStringSubmatch(f.When, -1) {
		for _, w := range regexp.MustCompile(`[A-Za-z_]+`).FindAllString(m[2], -1) {
			if m[1] != "" {
				if isState[strings.ToUpper(w)] {
					negated[strings.ToUpper(w)] = true
				}
			} else {
				named[strings.ToUpper(w)] = true
			}
		}
	}
	out := []string{}
	if len(negated) > 0 && len(named) == 0 {
		for _, v := range values {
			if !negated[strings.ToUpper(short[v])] && !negated[v] {
				out = append(out, v)
			}
		}
		return out
	}
	for _, v := range values {
		before := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(short[v]) + `\s+` + words + `\b`)
		whole := regexp.MustCompile(`\b` + regexp.QuoteMeta(v) + `\b`)
		if named[strings.ToUpper(short[v])] || named[v] || before.MatchString(f.When) || whole.MatchString(f.When) {
			out = append(out, v)
		}
	}
	if len(out) > 0 || strings.TrimSpace(f.When) != "" && len(failureStates(Failure{When: f.When}, values, short)) > 0 {
		return out
	}
	return failureStates(f, values, short)
}

func failureStates(f Failure, values []string, short map[string]string) []string {
	out, not := []string{}, []string{}
	for _, v := range values {
		name := `(?:` + regexp.QuoteMeta(short[v]) + `|` + regexp.QuoteMeta(v) + `)\b`
		if regexp.MustCompile(`(?i)\bnot\s+(?:in\s+)?(?:[A-Za-z_]+\s*(?:,|or)\s*)*` + name).MatchString(f.When) {
			not = append(not, v)
		} else if regexp.MustCompile(`(?i)\b` + name).MatchString(f.When) {
			out = append(out, v)
		}
	}
	if len(not) > 0 && len(out) == 0 {
		for _, v := range values {
			if !containsString(not, v) {
				out = append(out, v)
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	words := strings.ToLower(strings.Join(namecase.Words(f.Reason), " "))
	for _, v := range values {
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(strings.ToLower(short[v])) + `\b`)
		if words != "" && re.MatchString(words) {
			out = append(out, v)
		}
	}
	return out
}

func moveTo(transitions []transition, states []string, initial string) (*transition, string) {
	first := ""
	for _, state := range states {
		if state == initial {
			continue
		}
		if first == "" {
			first = state
		}
		for i := range transitions {
			if transitions[i].value == state {
				return &transitions[i], state
			}
		}
	}
	return nil, first
}

func probeable(f Failure) bool {
	return f.Unreachable == "" && (f.Code != 0 || f.Reason != "" || f.ConnectCode != "") && !isUnauthenticated(f) && !perItemFailure.MatchString(f.When)
}

func (p *Plan) probeStateRefusals(lib *Library, isTarget func(*chain.Step) bool) {
	for _, st := range append([]*chain.Step{}, p.Chain.Steps...) {
		if !isTarget(st) || p.isLogin(st.Call) {
			continue
		}
		c, ok := lib.Get(st.Call)
		if !ok {
			continue
		}
		m, err := p.cat.Lookup(st.Call)
		if err != nil {
			continue
		}
		for _, e := range append(p.entityStates(lib, st, c), p.flatEntityStates(lib, st, c)...) {
			values := e.state.EnumValues[1:]
			short := enumShort(e.state.EnumValues)
			initial := ""
			if pc, ok := lib.Get(e.producer.Call); ok {
				initial = stateIn([]string{pc.Exports[e.carrier], pc.Exports[e.idPath], pc.Summary}, values, short)
			}
			if initial == "" {
				initial = p.inferredInitial(lib, st, e.producer, e.carrier, values, short)
			}
			var transitions []transition
			for _, f := range lib.AllFailures(st.Call) {
				if !probeable(f) {
					continue
				}
				states := statesOf(f, values, short, e.carrier)
				if len(states) == 0 {
					continue
				}
				if transitions == nil {
					t := &listTarget{step: st, itemMsg: e.itemMsg, itemID: e.idField, carrier: e.carrier, flatState: e.flat}
					if e.flat {
						t.carrier = ""
					}
					transitions, _ = p.transitionsFor(lib, t, e.producer, values, short, initial)
				}
				planned, unreached := false, ""
				for _, state := range states {
					if state == initial {
						p.addStateRefusal(lib, st, m, e, f, transition{value: state}, short)
						planned = true
						continue
					}
					if move, _ := moveTo(transitions, []string{state}, initial); move != nil {
						p.addStateRefusal(lib, st, m, e, f, *move, short)
						planned = true
					} else if unreached == "" {
						unreached = state
					}
				}
				if !planned && unreached != "" {
					p.note("step %s: its contract declares %s for %s in %s, but no write rpc in the contracts says it moves "+
						"%s there (a summary or export naming %s), so no fixture is put in that state to probe it",
						st.ID, f.Label(), withArticle(e.carrier), short[unreached], withArticle(e.carrier), short[unreached])
				}
			}
		}
	}
}

func (p *Plan) addStateRefusal(lib *Library, st *chain.Step, m *catalog.Method, e stateEntity, f Failure, move transition, short map[string]string) {
	label := strings.ToLower(short[move.value])
	fixture := copyStep(e.producer, p.freeStepID(e.producer.ID+"_for_"+st.ID+"_"+label))
	fixture.Export = nil
	p.freshen(lib, fixture)
	renameStepRefs(fixture, e.producer.ID, fixture.ID)
	fixture.Description = fmt.Sprintf("as %s, a %s of its own for %s to find %s.", e.producer.ID, e.carrier, st.ID, short[move.value])
	p.assertEcho(fixture)
	fixtureID := "${" + fixture.ID + "." + e.idPath + "}"

	if move.method == nil {
		fixture.Description = fmt.Sprintf("as %s, a %s of its own for %s to find still %s.", e.producer.ID, e.carrier, st.ID, short[move.value])
		p.refuseIn(lib, st, m, e, f, fixture, nil, short[move.value])
		return
	}
	body := catalog.ScaffoldWith(move.method.Input(), catalog.ScaffoldOptions{})
	setBodyPath(body, move.field, fixtureID)
	moved := &chain.Step{
		ID:          p.freeStepID(defaultID(move.method.Name) + "_to_" + label + "_for_" + st.ID),
		Description: fmt.Sprintf("moves %s to %s, the state in which %s must be refused.", fixture.ID, short[move.value], st.ID),
		Call:        move.method.FullName,
		Auth:        move.contract.Auth,
		Body:        body,
		Expect:      append(SuccessExpectation(move.method), chain.Expectation{Path: e.carrier + "." + e.state.Name, Equals: move.value}),
	}
	if move.flat {
		moved.Expect = SuccessExpectation(move.method)
		if move.status != "" {
			moved.Expect = append(moved.Expect, chain.Expectation{Path: move.status, Equals: move.value})
		}
		contractValues(moved.Body, move.contract, move.method)
		setBodyPath(moved.Body, move.field, fixtureID)
	}
	p.refuseIn(lib, st, m, e, f, fixture, moved, short[move.value])
}

func (p *Plan) refuseIn(lib *Library, st *chain.Step, m *catalog.Method, e stateEntity, f Failure, fixture, moved *chain.Step, state string) {
	label := strings.ToLower(state)
	fixtureID := "${" + fixture.ID + "." + e.idPath + "}"
	refused := copyStep(st, p.freeStepID(st.ID+"_when_"+label))
	refused.Export = nil
	if !chain.IsReadOnlyCall(st.Call) {
		p.freshen(lib, refused)
	}
	if _, list := st.Body[e.field].([]any); list {
		setBodyPath(refused.Body, e.field, []any{fixtureID})
	} else {
		setBodyPath(refused.Body, e.field, fixtureID)
	}
	refused.Expect = refusalOf(m, f)
	refused.Description = fmt.Sprintf("on %s already %s: refused with %s (%s), and nothing it would have changed moves.",
		withArticle(e.carrier), state, f.Label(), strings.TrimSpace(f.When))
	if p.moved == nil {
		p.moved = map[string]bool{}
	}
	p.moved[fixture.ID] = true
	p.Chain.Steps = append(p.Chain.Steps, fixture)
	if p.stateFixtures == nil {
		p.stateFixtures = map[string]int{}
	}
	if p.stateFixtures[e.producer.ID]++; p.stateFixtures[e.producer.ID] > 1 {
		p.giveOwnParents(&listTarget{own: p.parentsNotReused(lib, fixture)}, fixture, nil)
	}
	how := fmt.Sprintf("leaves a fresh %s in it, as %s makes one,", e.carrier, e.producer.ID)
	if moved != nil {
		p.Chain.Steps = append(p.Chain.Steps, moved)
		how = fmt.Sprintf("moves a fresh %s there with %s and", e.carrier, moved.ID)
	}
	p.Chain.Steps = append(p.Chain.Steps, p.guardUnchanged(lib, []*chain.Step{refused}, refused.ID)...)
	p.note("step %s: its contract declares %s for %s in %s, so %s %s %s expects exactly "+
		"%s, the reads around it asserting the %s and what it holds unchanged: a backend that answers another code, or "+
		"acts on the %s anyway, fails", st.ID, f.Label(), withArticle(e.carrier), state, fixture.ID, how,
		refused.ID, f.Label(), e.carrier, e.carrier)
}

func (p *Plan) inferredInitial(lib *Library, st, producer *chain.Step, noun string, values []string, short map[string]string) string {
	after := false
	for _, s := range p.Chain.Steps {
		if s == producer {
			after = true
			continue
		}
		if !after || s == st || chain.IsReadOnlyCall(s.Call) || isRefusalStep(s) || !readsStep(s, producer.ID) {
			continue
		}
		refused := map[string]bool{}
		for _, f := range lib.AllFailures(s.Call) {
			if probeable(f) {
				for _, v := range statesOf(f, values, short, noun) {
					refused[v] = true
				}
			}
		}
		left := []string{}
		for _, v := range values {
			if !refused[v] {
				left = append(left, v)
			}
		}
		if len(left) == 1 && len(refused) > 0 {
			return left[0]
		}
		return ""
	}
	return ""
}

func refusalOf(m *catalog.Method, f Failure) []chain.Expectation {
	if f.ConnectCode != "" && f.Code == 0 {
		return refusalFor(m, f)
	}
	if listPath, verdict, ok := strings.Cut(chain.ItemEnvelope(), "[]."); ok && f.Reason != "" && f.Code == 0 && !malformedFailure(f) &&
		chain.ItemEnvelopeDeclared(catalog.DescribeMessage(m.Output()).Fields) {
		return append(SuccessExpectation(m), chain.Expectation{Path: listPath + ".0." + verdict, Equals: f.Reason})
	}
	return withoutAbsentCarrier(refusalExpectations(m, f))
}

func withArticle(noun string) string {
	if noun != "" && strings.ContainsRune("aeiouAEIOU", rune(noun[0])) {
		return "an " + noun
	}
	return "a " + noun
}

var alreadyHeld = regexp.MustCompile(`(?i)\balready\b`)

func (p *Plan) parentsNotReused(lib *Library, st *chain.Step) []string {
	out := []string{}
	for _, f := range lib.AllFailures(canonicalCall(p.cat, st.Call)) {
		if !probeable(f) {
			continue
		}
		if _, unique := uniquenessNoun(f); !unique && !strings.HasPrefix(camelReason(f.Reason), "Already") && !alreadyHeld.MatchString(f.When) {
			continue
		}
		fields := []string{f.Field}
		if f.Field == "" {
			fields = nounsNamed(st.Body, f.When)
		}
		for _, field := range fields {
			v, _ := bodyValue(st.Body, field)
			text, _ := v.(string)
			if src, ok := refSource(text); ok && !containsString(out, src) {
				if parent := p.stepByID(src); parent != nil && !chain.IsReadOnlyCall(parent.Call) {
					out = append(out, src)
				}
			}
		}
	}
	return out
}

func nounsNamed(body map[string]any, when string) []string {
	out := []string{}
	for _, key := range slices.Sorted(maps.Keys(body)) {
		noun := strings.TrimSuffix(strings.TrimSuffix(key, "_id"), "Id")
		if noun != key && mentionsField(when, noun) {
			out = append(out, key)
		}
	}
	return out
}

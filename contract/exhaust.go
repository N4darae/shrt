package contract

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/namecase"
)

var levelAtZero = regexp.MustCompile(`(?i)\bthe\s+([a-z][a-z0-9_]*)'s\s+([a-z][a-z0-9_]*)\s+is\s+(?:0|zero)\b`)

const mostFills = 5

func (p *Plan) probeExhaustion(lib *Library, isTarget func(*chain.Step) bool) {
	for _, st := range append([]*chain.Step{}, p.Chain.Steps...) {
		if !isTarget(st) || chain.IsReadOnlyCall(st.Call) || p.isLogin(st.Call) || effectOutcome(st) != outcomeSuccess {
			continue
		}
		m, err := p.cat.Lookup(st.Call)
		if err != nil || len(quantityPaths(st.Body, catalog.DescribeMessage(m.Input()).Fields)) > 0 {
			continue
		}
		for _, f := range lib.AllFailures(st.Call) {
			if !probeable(f) {
				continue
			}
			if at := levelAtZero.FindStringSubmatch(f.When); at != nil {
				p.addExhaustion(lib, st, m, f, at[1], at[2])
			}
		}
	}
}

func (p *Plan) addExhaustion(lib *Library, st *chain.Step, m *catalog.Method, f Failure, noun, level string) {
	var en entityRead
	found := false
	for _, e := range p.entitiesOf(lib, st) {
		if namecase.Equal(e.carrier, noun) && containsFold(e.scalars, level) && readsStep(st, e.producer.ID) && !found {
			en, found = e, true
		}
	}
	if !found {
		return
	}
	pm, err := p.cat.Lookup(en.producer.Call)
	if err != nil {
		return
	}
	pc, _ := lib.Get(canonicalCall(p.cat, en.producer.Call))
	field, key := "", ""
	for _, fd := range catalog.DescribeMessage(pm.Input()).Fields {
		k, sent := namecase.LookupKey(en.producer.Body, fd.Name)
		if sent && chain.IsNumericKind(fd.Kind) && strings.HasSuffix(namecase.Fold(level), namecase.Fold(fd.Name)) {
			field, key = fd.Name, k
		}
	}
	if field == "" {
		return
	}
	least := int64(1)
	if pc != nil {
		if n, _, ok := statedMinimum(lib, canonicalCall(p.cat, en.producer.Call), pc, field); ok {
			least = n
		}
	}
	if least < 1 || least > mostFills {
		return
	}
	label := defaultID(f.Reason)
	if label == "" {
		label = "used_up"
	}
	parent := copyStep(en.producer, p.freeStepID(en.producer.ID+"_for_"+label))
	parent.Export = nil
	if _, text := en.producer.Body[key].(string); text {
		parent.Body[key] = strconv.FormatInt(least, 10)
	} else {
		parent.Body[key] = least
	}
	p.freshen(lib, parent)
	renameStepRefs(parent, en.producer.ID, parent.ID)
	parent.Description = fmt.Sprintf("as %s, with %s %d, the least its contract allows, so %d %s use it up.", en.producer.ID, field, least, least, shortRPC(st.Call))
	p.Chain.Steps = append(p.Chain.Steps, parent)
	others := &listTarget{}
	for _, id := range referencedSteps(st.Body) {
		if src := p.stepByID(id); src != nil && id != en.producer.ID && !chain.IsReadOnlyCall(src.Call) {
			others.own = append(others.own, id)
		}
	}
	fills := []string{}
	for i := int64(0); i < least; i++ {
		fill := copyStep(st, p.freeStepID(st.ID+"_fill_for_"+label))
		fill.Export = nil
		p.freshen(lib, fill)
		renameStepRefs(fill, en.producer.ID, parent.ID)
		renameStepRefs(fill, st.ID, fill.ID)
		fill.Description = fmt.Sprintf("takes a place of %s, %d of %d.", parent.ID, i+1, least)
		p.Chain.Steps = append(p.Chain.Steps, fill)
		p.giveOwnParents(others, fill, nil)
		fills = append(fills, fill.ID)
	}
	refused := copyStep(st, p.freeStepID(st.ID+"_when_"+label))
	refused.Export = nil
	p.freshen(lib, refused)
	renameStepRefs(refused, en.producer.ID, parent.ID)
	refused.Expect = refusalOf(m, f)
	refused.Description = fmt.Sprintf("once more on %s, now used up: refused with %s (%s), and nothing it would have changed moves.",
		parent.ID, f.Label(), strings.TrimSpace(f.When))
	guarded := p.guardUnchanged(lib, []*chain.Step{refused}, refused.ID)
	p.Chain.Steps = append(p.Chain.Steps, guarded...)
	p.giveOwnParents(others, refused, nil)
	p.note("step %s: its contract declares %s when %s, so %s opens %s with %s %d, the least its contract allows, %s %s it, and "+
		"%s expects exactly %s: a backend that lets one call more through fails", st.ID, f.Label(), strings.TrimSpace(f.When),
		parent.ID, withArticle(noun), field, least, strings.Join(fills, ", "), pluralVerb(len(fills), "fills", "fill"), refused.ID, f.Label())
}

func containsFold(list []string, name string) bool {
	for _, s := range list {
		if namecase.Equal(s, name) {
			return true
		}
	}
	return false
}

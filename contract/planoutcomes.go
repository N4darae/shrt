package contract

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/namecase"
)

var increaseWord = regexp.MustCompile(`(?i)\b(increase[sd]?|add[sd]?|raise[sd]?|top[s]? up)\b`)

func (p *Plan) assertOutcomes(lib *Library) {
	ids := []string{}
	aliasOf := map[string]string{}
	for node, id := range p.stepOf {
		if _, alias := SplitNode(node); alias != "" {
			aliasOf[id] = alias
		}
	}
	for _, st := range p.Chain.Steps {
		if st.AllowFail || isRefusalStep(st) {
			continue
		}
		m, err := p.cat.Lookup(st.Call)
		if err != nil {
			continue
		}
		c, ok := lib.Get(m.FullName)
		if !ok {
			continue
		}
		c, own := withAliasFacts(c, aliasOf[st.ID])
		inferred := own || AssertsOnlyVerdict(st)
		if !inferred && !p.isTargetStep(st.ID) || len(DeclaredFacts(c)) == 0 {
			continue
		}
		extra := []chain.Expectation{}
		if AssertsOnlyVerdict(st) {
			extra = p.outcomeExpectations(st, m, c)
		}
		if len(extra) == 0 && inferred {
			for _, e := range p.exportedFieldExpectations(st, m, c) {
				if !hasExpectOn(st, e.Path) {
					extra = append(extra, e)
				}
			}
		}
		for _, e := range append(statedValues(m, c), p.statedRefs(st, m, c)...) {
			if p.isTargetStep(st.ID) && !hasExpectOn(st, e.Path) {
				extra = append(slices.DeleteFunc(extra, func(x chain.Expectation) bool { return x.Path == e.Path }), e)
			}
		}
		for _, e := range statedFloors(m, c) {
			if inferred && !hasExpectOn(st, e.Path) {
				extra = append(extra, e)
			}
		}
		for _, e := range aliasIDs(m, c.Aliases[aliasOf[st.ID]]) {
			if inferred && !hasExpectOn(st, e.Path) && !hasExpectation(extra, e.Path) {
				extra = append(extra, e)
			}
		}
		if len(extra) > 0 {
			st.Expect = append(st.Expect, extra...)
			ids = append(ids, st.ID)
		}
		if aliasOf[st.ID] == "" && p.isTargetStep(st.ID) {
			p.noteConditionalFacts(st, m, c)
		}
	}
	if len(ids) > 0 {
		p.note("%s %s %s what %s contract declares beyond the verdict: "+
			"a reference the request sent read back, the state the contract names, the id a create returns, a stock level "+
			"at least the quantity added, each item of a batch, a number the contract says is never negative; that is the plan's floor, so add the values your test data "+
			"should produce", pluralVerb(len(ids), "step", "steps"), strings.Join(clipList(ids, 6), ", "),
			pluralVerb(len(ids), "asserts", "assert"), pluralVerb(len(ids), "its", "their"))
	}
}

var neverNegative = regexp.MustCompile(`(?i)\bnever (?:goes )?(?:negative|below (?:0|zero))\b|\bnon-?negative\b|\bnot negative\b|\bat least (?:0|zero)\b`)

func StatedAliases(c *RPCContract) []string {
	out := []string{}
	for _, name := range sortedAliasNames(c.Aliases) {
		if a := c.Aliases[name]; a != nil && len(a.Exports)+len(a.Terminal) > 0 {
			out = append(out, name)
		}
	}
	return out
}

func withAliasFacts(c *RPCContract, alias string) (*RPCContract, bool) {
	a := c.Aliases[alias]
	if alias == "" || a == nil || len(a.Exports)+len(a.Terminal) == 0 {
		return c, false
	}
	merged := *c
	merged.Exports, merged.Terminal = maps.Clone(c.Exports), maps.Clone(c.Terminal)
	if merged.Exports == nil {
		merged.Exports = map[string]string{}
	}
	if merged.Terminal == nil {
		merged.Terminal = map[string]string{}
	}
	for name, text := range a.Exports {
		delete(merged.Terminal, name)
		merged.Exports[name] = text
	}
	for name, text := range a.Terminal {
		delete(merged.Exports, name)
		merged.Terminal[name] = text
	}
	return &merged, true
}

func (p *Plan) noteConditionalFacts(st *chain.Step, m *catalog.Method, c *RPCContract) {
	unasserted := []string{}
	for _, name := range DeclaredFacts(c) {
		text := c.Exports[name] + " " + c.Terminal[name]
		if f := fieldByName(catalog.DescribeMessage(m.Output()).Fields, name); f == nil || f.Repeated || f.Kind == "message" ||
			!conditionalClause.MatchString(text) || hasExpectOn(st, f.Name) || statedEqual.MatchString(strings.TrimSpace(text)) || p.paged[st.ID] == f.Name {
			continue
		}
		unasserted = append(unasserted, fmt.Sprintf("%s (%s)", name, strings.TrimSpace(text)))
	}
	if len(unasserted) > 0 {
		p.gap("step %s: %s %s only in some cases, so nothing asserts %s: give the rpc an alias whose fields set that case up "+
			"and state the value there (aliases.<name>.terminal: or exports:), and plan <rpc>@<name>", st.ID,
			strings.Join(unasserted, ", "), pluralVerb(len(unasserted), "holds", "hold"), pluralVerb(len(unasserted), "it", "them"))
	}
}

func aliasIDs(m *catalog.Method, a *AliasContract) []chain.Expectation {
	if a == nil {
		return nil
	}
	out := []chain.Expectation{}
	for _, name := range sortedKeys(a.Exports) {
		f := fieldByName(catalog.DescribeMessage(m.Output()).Fields, name)
		if f != nil && f.Kind == "string" && !f.Repeated && IsEntityIDField(f.Name) && !conditionalClause.MatchString(a.Exports[name]) {
			out = append(out, chain.Expectation{Path: f.Name, NotEmpty: true})
		}
	}
	return out
}

func hasExpectation(list []chain.Expectation, path string) bool {
	for _, e := range list {
		if e.Path == path {
			return true
		}
	}
	return false
}

var (
	aboveZero    = regexp.MustCompile(`(?i)\b(?:more|greater) than (?:0|zero)\b|\bpositive\b|\babove (?:0|zero)\b`)
	notAboveZero = regexp.MustCompile(`(?i)\b(?:non-?|not |never |no longer )positive\b|\b(?:not|never) (?:more|greater) than (?:0|zero)\b|\b(?:not|never) above (?:0|zero)\b`)
)

var statedEqual = regexp.MustCompile(`^\s*(?i:equals)\s+((?i:the empty string|an empty string)|""|''|-?\d+|[A-Z][A-Z0-9]*(?:_[A-Z0-9]+)+|[A-Z]{2,}[A-Z0-9]*)(?:\s*$|[\s,;.(])`)

var statedOwn = regexp.MustCompile(`(?i)^\s*equals\s+the\s+([a-z][a-z ]*?)'s\s+([a-z][a-z0-9_]*)\b`)

func (p *Plan) statedRefs(st *chain.Step, m *catalog.Method, c *RPCContract) []chain.Expectation {
	out := []chain.Expectation{}
	for _, name := range DeclaredFacts(c) {
		f := fieldByName(catalog.DescribeMessage(m.Output()).Fields, name)
		match := statedOwn.FindStringSubmatch(strings.TrimSpace(c.Exports[name] + " " + c.Terminal[name]))
		if f == nil || f.Repeated || f.Kind == "message" || match == nil {
			continue
		}
		if src, path := p.answeredBefore(st, namecase.Words(match[1]), match[2], f.Kind); src != "" {
			out = append(out, chain.Expectation{Path: f.Name, Equals: "${" + src + "." + path + "}"})
		}
	}
	return out
}

func (p *Plan) answeredBefore(st *chain.Step, noun []string, field, kind string) (string, string) {
	seen := map[string]bool{st.ID: true}
	queue := linkedSteps(st.Body)
	first, firstPath := "", ""
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		src := p.stepByID(id)
		if seen[id] || src == nil {
			continue
		}
		seen[id] = true
		queue = append(queue, linkedSteps(src.Body)...)
		sm, err := p.cat.Lookup(src.Call)
		if err != nil {
			continue
		}
		path := ""
		for _, out := range catalog.DescribeMessage(sm.Output()).Fields {
			switch {
			case out.Name == field && !out.Repeated && out.Kind == kind:
				path = out.Name
			case out.Kind == "message" && !out.Repeated && path == "":
				if sf := fieldByName(out.Fields, field); sf != nil && !sf.Repeated && sf.Kind == kind {
					path = out.Name + "." + sf.Name
				}
			}
		}
		if path == "" {
			continue
		}
		words := namecase.Words(sm.Name)
		if len(noun) > 0 && slices.Contains(words, noun[len(noun)-1]) {
			return id, path
		}
		if first == "" {
			first, firstPath = id, path
		}
	}
	return first, firstPath
}

var linkedRef = regexp.MustCompile(`\$\{(?:steps\.)?([A-Za-z_][A-Za-z0-9_]*)\.`)

func linkedSteps(v any) []string {
	raw, _ := json.Marshal(v)
	out := []string{}
	for _, m := range linkedRef.FindAllStringSubmatch(string(raw), -1) {
		switch m[1] {
		case "vars", "env", "exports", "steps":
			continue
		}
		if !containsString(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

func statedValues(m *catalog.Method, c *RPCContract) []chain.Expectation {
	out := []chain.Expectation{}
	for _, name := range DeclaredFacts(c) {
		f := fieldByName(catalog.DescribeMessage(m.Output()).Fields, name)
		text := strings.TrimSpace(c.Exports[name] + " " + c.Terminal[name])
		match := statedEqual.FindStringSubmatch(text)
		if f == nil || f.Repeated || f.Kind == "message" || match == nil || regexp.MustCompile(`(?i)\b(?:if|when|whenever|unless)\b`).MatchString(text) {
			continue
		}
		v := match[1]
		switch {
		case strings.Contains(strings.ToLower(v), "empty") || v == `""` || v == "''":
			if f.Kind == "string" {
				out = append(out, chain.Expectation{Path: f.Name, Equals: ""})
			}
		case chain.IsNumericKind(f.Kind):
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				out = append(out, chain.Expectation{Path: f.Name, Equals: n})
			}
		case f.Kind == "enum" && containsString(f.EnumValues, v), f.Kind == "string":
			out = append(out, chain.Expectation{Path: f.Name, Equals: v})
		}
	}
	return out
}

func statedFloors(m *catalog.Method, c *RPCContract) []chain.Expectation {
	numbers := []string{}
	for _, name := range DeclaredFacts(c) {
		if f := fieldByName(catalog.DescribeMessage(m.Output()).Fields, name); f != nil && chain.IsNumericKind(f.Kind) && !f.Repeated {
			numbers = append(numbers, f.Name)
		}
	}
	out := []chain.Expectation{}
	for _, name := range numbers {
		said := c.Exports[name] + " " + c.Terminal[name] + " " + c.SoftSignals[name]
		if len(numbers) == 1 {
			said += " " + c.Summary
		}
		own := c.Exports[name] + " " + c.Terminal[name] + " " + c.SoftSignals[name]
		switch {
		case aboveZero.MatchString(own) && !notAboveZero.MatchString(own) && !conditionalClause.MatchString(own):
			out = append(out, chain.Expectation{Path: name, Gt: 0})
		case neverNegative.MatchString(said):
			out = append(out, chain.Expectation{Path: name, Gte: 0})
		}
	}
	return out
}

func declaresFact(c *RPCContract, name string) bool {
	for _, section := range []map[string]string{c.Exports, c.Terminal, c.SoftSignals} {
		if _, ok := section[name]; ok {
			return true
		}
	}
	return false
}

func (p *Plan) outcomeExpectations(st *chain.Step, m *catalog.Method, c *RPCContract) []chain.Expectation {
	out := []chain.Expectation{}
	read := chain.IsReadOnlyCall(m.FullName)
	inputs := catalog.DescribeMessage(m.Input()).Fields
	carriers := []*catalog.Field{}
	scalars := []*catalog.Field{}
	for _, fd := range catalog.DescribeMessage(m.Output()).Fields {
		switch {
		case fd.Repeated || fd.MapKey != "" || fd.Name == chain.EnvelopeField() || IsVerdictFieldName(fd.Name):
		case fd.Kind == "message":
			carriers = append(carriers, fd)
		default:
			scalars = append(scalars, fd)
		}
	}
	if len(carriers) == 1 {
		car := carriers[0]
		for _, f := range inputs {
			if f.Repeated || f.MapKey != "" || f.Kind == "message" {
				continue
			}
			key, ok := namecase.LookupKey(st.Body, f.Name)
			if !ok {
				continue
			}
			text, _ := st.Body[key].(string)
			src, isRef := refSource(text)
			if !isRef || src == "vars" || src == "env" || p.stepByID(src) == nil {
				continue
			}
			if sub := fieldByName(car.Fields, f.Name); sub != nil && sub.Kind == f.Kind && !sub.Repeated {
				out = append(out, chain.Expectation{Path: car.Name + "." + sub.Name, Equals: text})
			}
		}
		if !read {
			out = append(out, stateExpectations(car, c)...)
		}
		if len(out) == 0 && !read {
			for _, sub := range car.Fields {
				if IsEntityIDField(sub.Name) && sub.Kind == "string" && !sub.Repeated {
					out = append(out, chain.Expectation{Path: car.Name + "." + sub.Name, NotEmpty: true})
					break
				}
			}
		}
		return out
	}
	if read || len(carriers) > 0 {
		return out
	}
	if list := p.batchOutcomes(st, m, c); len(list) > 0 {
		return list
	}
	if !increaseWord.MatchString(c.Summary) && !c.Effects.increases() {
		return out
	}
	for _, f := range inputs {
		if f.Repeated || !chain.IsNumericKind(f.Kind) || !isQuantityName(f.Name) {
			continue
		}
		key, ok := namecase.LookupKey(st.Body, f.Name)
		if !ok {
			continue
		}
		if _, literal := numericValue(st.Body[key]); !literal {
			continue
		}
		for _, o := range scalars {
			if chain.IsNumericKind(o.Kind) && strings.HasPrefix(o.Name, f.Name+"_") && declaresFact(c, o.Name) {
				out = append(out, chain.Expectation{Path: o.Name, Gte: "${steps." + st.ID + ".request." + key + "}"})
			}
		}
	}
	return out
}

func stateExpectations(car *catalog.Field, c *RPCContract) []chain.Expectation {
	out := []chain.Expectation{}
	for _, sub := range car.Fields {
		if len(sub.EnumValues) < 2 || sub.Repeated {
			continue
		}
		if v := stateIn([]string{c.Exports[car.Name], c.Summary}, sub.EnumValues[1:], enumShort(sub.EnumValues)); v != "" {
			out = append(out, chain.Expectation{Path: car.Name + "." + sub.Name, Equals: v})
		}
	}
	return out
}

func (p *Plan) assertStates(lib *Library) {
	for _, st := range p.Chain.Steps {
		if st.AllowFail || isRefusalStep(st) || effectOutcome(st) != outcomeSuccess || chain.IsReadOnlyCall(st.Call) || p.streams(st) {
			continue
		}
		m, err := p.cat.Lookup(st.Call)
		if err != nil {
			continue
		}
		c, ok := lib.Get(m.FullName)
		car := singleCarrier(m)
		if !ok || car == nil || len(DeclaredFacts(c)) == 0 {
			continue
		}
		for _, e := range stateExpectations(car, c) {
			if !hasExpectOn(st, e.Path) {
				st.Expect = append(st.Expect, e)
			}
		}
	}
}

func (p *Plan) assertStreamEcho() {
	for _, st := range p.Chain.Steps {
		if !p.streams(st) || st.AllowFail || isRefusalStep(st) {
			continue
		}
		m, err := p.cat.Lookup(st.Call)
		if err != nil {
			continue
		}
		car := singleCarrier(m)
		if car == nil {
			continue
		}
		for _, f := range catalog.DescribeMessage(m.Input()).Fields {
			key, ok := namecase.LookupKey(st.Body, f.Name)
			if !ok || f.Repeated || !IsEntityIDField(f.Name) {
				continue
			}
			text, _ := st.Body[key].(string)
			src, isRef := refSource(text)
			if !isRef || src == "vars" || src == "env" || p.stepByID(src) == nil {
				continue
			}
			path := catalog.StreamMessages + ".0." + car.Name + "." + f.Name
			if sub := fieldByName(car.Fields, f.Name); sub != nil && sub.Kind == f.Kind && !sub.Repeated && !hasExpectOn(st, path) {
				st.Expect = append(st.Expect, chain.Expectation{Path: path, Equals: text})
			}
		}
	}
}

func (p *Plan) assertTimestamps(lib *Library) {
	for _, st := range p.Chain.Steps {
		if isRefusalStep(st) || st.AllowFail {
			continue
		}
		m, err := p.cat.Lookup(st.Call)
		if err != nil {
			continue
		}
		c, ok := lib.Get(m.FullName)
		if !ok {
			c = &RPCContract{}
		}
		notes := len(p.Notes)
		extra := p.timestampExpectations(st, m, c, lib.DescriptionOf(lib.Domain(m.FullName)))
		p.Notes = p.Notes[:notes]
		for _, e := range extra {
			if !hasExpectOn(st, e.Path) && !assertsAbsentPrefix(st, e.Path) {
				st.Expect = append(st.Expect, e)
			}
		}
	}
}

func assertsAbsentPrefix(st *chain.Step, path string) bool {
	for _, e := range st.Expect {
		if e.Exists != nil && !*e.Exists && (e.Path == path || strings.HasPrefix(path, e.Path+".")) {
			return true
		}
	}
	return false
}

func (p *Plan) batchOutcomes(st *chain.Step, m *catalog.Method, c *RPCContract) []chain.Expectation {
	var results, lines *catalog.Field
	for _, fd := range catalog.DescribeMessage(m.Output()).Fields {
		if fd.Repeated && fd.Kind == "message" && fd.MapKey == "" {
			if results != nil {
				return nil
			}
			results = fd
		}
	}
	var ids *catalog.Field
	for _, fd := range catalog.DescribeMessage(m.Input()).Fields {
		switch {
		case !fd.Repeated || fd.MapKey != "":
		case fd.Kind != "message":
			ids = fd
		case lines != nil:
			return nil
		default:
			lines = fd
		}
	}
	if results != nil && lines == nil && ids != nil {
		return p.idBatchOutcomes(st, ids, results)
	}
	if results == nil || lines == nil {
		return nil
	}
	key, ok := namecase.LookupKey(st.Body, lines.Name)
	if !ok {
		return nil
	}
	items, _ := st.Body[key].([]any)
	if len(items) == 0 {
		return nil
	}
	verdict := ""
	if listPath, field, ok := strings.Cut(chain.ItemEnvelope(), "[]."); ok && listPath == results.Name {
		verdict = field
	}
	increase := increaseWord.MatchString(c.Summary) || c.Effects.increases()
	out := []chain.Expectation{}
	for i, raw := range items {
		item, _ := raw.(map[string]any)
		prefix := results.Name + "." + itoa(i) + "."
		if verdict != "" {
			out = append(out, chain.Expectation{Path: prefix + verdict, Equals: chain.EnvelopeOK()})
		}
		for _, f := range lines.Fields {
			k, ok := namecase.LookupKey(item, f.Name)
			if !ok || f.Repeated || f.Kind == "message" {
				continue
			}
			text, _ := item[k].(string)
			if src, isRef := refSource(text); isRef && src != "vars" && src != "env" && p.stepByID(src) != nil {
				if sub := fieldByName(results.Fields, f.Name); sub != nil && sub.Kind == f.Kind && !sub.Repeated {
					out = append(out, chain.Expectation{Path: prefix + sub.Name, Equals: text})
				}
				continue
			}
			if _, literal := numericValue(item[k]); !increase || !literal || !isQuantityName(f.Name) {
				continue
			}
			for _, o := range results.Fields {
				if chain.IsNumericKind(o.Kind) && !o.Repeated && strings.HasPrefix(o.Name, f.Name+"_") {
					out = append(out, chain.Expectation{Path: prefix + o.Name,
						Gte: "${steps." + st.ID + ".request." + key + "." + itoa(i) + "." + k + "}"})
				}
			}
		}
	}
	out = append(out, chain.Expectation{Path: results.Name + "." + itoa(len(items)), Exists: boolPtr(false)})
	return out
}

func (p *Plan) idBatchOutcomes(st *chain.Step, ids, results *catalog.Field) []chain.Expectation {
	key, ok := namecase.LookupKey(st.Body, ids.Name)
	items, _ := st.Body[key].([]any)
	listPath, verdict, cut := strings.Cut(chain.ItemEnvelope(), "[].")
	if !ok || len(items) == 0 || !cut || listPath != results.Name {
		return nil
	}
	echo := fieldByName(results.Fields, strings.TrimSuffix(ids.Name, "s"))
	out := []chain.Expectation{}
	for i, raw := range items {
		prefix := results.Name + "." + itoa(i) + "."
		out = append(out, chain.Expectation{Path: prefix + verdict, Equals: chain.EnvelopeOK()})
		text, _ := raw.(string)
		if src, isRef := refSource(text); echo != nil && echo.Kind == ids.Kind && !echo.Repeated && isRef && p.stepByID(src) != nil {
			out = append(out, chain.Expectation{Path: prefix + echo.Name, Equals: text})
		}
	}
	return append(out, chain.Expectation{Path: results.Name + "." + itoa(len(items)), Exists: boolPtr(false)})
}

func itoa(i int) string {
	return strconv.Itoa(i)
}

func (p *Plan) exportedFieldExpectations(st *chain.Step, m *catalog.Method, c *RPCContract) []chain.Expectation {
	if chain.IsReadOnlyCall(m.FullName) {
		return nil
	}
	out := []chain.Expectation{}
	fields := catalog.DescribeMessage(m.Output()).Fields
	for _, name := range DeclaredFacts(c) {
		f := fieldByName(fields, name)
		if f == nil || f.Repeated || f.MapKey != "" {
			continue
		}
		if said := c.Exports[f.Name] + " " + c.Terminal[f.Name]; f.Kind == "enum" && len(f.EnumValues) > 1 && !conditionalClause.MatchString(said) && !hedged.MatchString(said) {
			if states := failureStates(Failure{When: said}, f.EnumValues[1:], enumShort(f.EnumValues)); len(states) == 1 {
				out = append(out, chain.Expectation{Path: f.Name, Equals: states[0]})
				continue
			}
		}
		if f.Kind == "enum" || f.Kind == "string" && (ownEntityID(m, f.Name) || summaryCreates(c, f.Name) || p.takenFrom(m, f.Name) && !conditionalClause.MatchString(c.Exports[f.Name]+" "+c.Terminal[f.Name]) || p.readLater(st, f.Name)) {
			out = append(out, chain.Expectation{Path: f.Name, NotEmpty: true})
		}
	}
	return out
}

func (p *Plan) readLater(st *chain.Step, field string) bool {
	wants := []string{"${" + st.ID + "." + field + "}"}
	for name, path := range st.Export {
		if path == field {
			wants = append(wants, "${exports."+name+"}", "${"+name+"}")
		}
	}
	after := false
	for _, s := range p.Chain.Steps {
		if s == st {
			after = true
			continue
		}
		if !after {
			continue
		}
		raw, _ := json.Marshal([]any{s.Body, s.Headers})
		for _, w := range wants {
			if strings.Contains(string(raw), w) {
				return true
			}
		}
	}
	return false
}

func (p *Plan) takenFrom(m *catalog.Method, field string) bool {
	if p.lib == nil {
		return false
	}
	for _, rpc := range p.lib.RPCs() {
		c, ok := p.lib.Get(rpc)
		if !ok {
			continue
		}
		for _, fc := range c.FieldsFor("") {
			if fc == nil || fc.From == "" {
				continue
			}
			if ref, err := ParseRef(fc.From); err == nil && ref.Path == field && canonicalCall(p.cat, ref.RPC) == m.FullName {
				return true
			}
		}
	}
	return false
}

var hedged = regexp.MustCompile(`(?i)\b(?:never|no longer|not|until|once|before|for example|such as|like)\b|\be\.g\.`)

var conditionalClause = regexp.MustCompile(`(?i)\b(?:if|when|whenever|unless|only|may|might|optionally|empty)\b`)

func summaryCreates(c *RPCContract, field string) bool {
	if c == nil || !IsEntityIDField(field) {
		return false
	}
	words := namecase.Words(field)
	if len(words) < 2 || words[len(words)-1] != "id" {
		return false
	}
	noun := strings.Join(words[:len(words)-1], `\s+`)
	creates := regexp.MustCompile(`(?i)\bcreat(?:e|es|ing)\s+(?:a|an|one|the|its|new)\s+(?:new\s+)?` + noun + `\b`)
	loc := creates.FindStringIndex(c.Summary)
	if loc == nil {
		return false
	}
	start := strings.LastIndexAny(c.Summary[:loc[0]], ".;") + 1
	end := loc[1]
	if i := strings.IndexAny(c.Summary[end:], ".;"); i >= 0 {
		end += i
	} else {
		end = len(c.Summary)
	}
	return !conditionalClause.MatchString(c.Summary[start:end])
}

func ownEntityID(m *catalog.Method, field string) bool {
	if !IsEntityIDField(field) {
		return false
	}
	noun := namecase.Fold(strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(field, "id_"), "_id"), "id"))
	return noun != "" && strings.Contains(namecase.Fold(m.Name), noun)
}

package contract

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/namecase"
	"gopkg.in/yaml.v3"
)

const (
	EffectNone    = "none"
	EffectZero    = "zero"
	EffectPerItem = "per_item"
)

type Effects map[string]*Effect

type Effect struct {
	Increase string `yaml:"increase,omitempty" json:"increase,omitempty"`
	Decrease string `yaml:"decrease,omitempty" json:"decrease,omitempty"`
	Of       string `yaml:"of,omitempty" json:"of,omitempty"`
	Restore  string `yaml:"restore,omitempty" json:"restore,omitempty"`
	Sum      string `yaml:"sum,omitempty" json:"sum,omitempty"`
	Times    string `yaml:"times,omitempty" json:"times,omitempty"`
	On       string `yaml:"on,omitempty" json:"on,omitempty"`
	Starts   string `yaml:"starts,omitempty" json:"starts,omitempty"`
	Is       string `yaml:"-" json:"is,omitempty"`
}

var (
	effectWords = []string{EffectNone, EffectZero, EffectPerItem}
	effectKeys  = []string{"increase", "decrease", "of", "restore", "sum", "times", "on", "starts"}
)

const effectShape = "none, zero, per_item, or a map such as {increase: <request field>}"

func (e *Effects) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode && (n.Tag == "!!null" || IsTodo(n.Value)) {
		*e = nil
		return nil
	}
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: effects maps a field name to its effect (%s)", n.Line, effectShape)
	}
	out := Effects{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if v.Kind == yaml.ScalarNode && IsTodo(v.Value) {
			continue
		}
		eff := &Effect{}
		if err := eff.decode(v); err != nil {
			return fmt.Errorf("line %d: effects.%s: %v", v.Line, k.Value, err)
		}
		out[k.Value] = eff
	}
	*e = out
	return nil
}

func (e *Effect) decode(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		if containsString(effectWords, n.Value) {
			e.Is = n.Value
			return nil
		}
		return fmt.Errorf("%q is not an effect: write %s%s", n.Value, effectShape, suggest(n.Value, effectWords))
	case yaml.MappingNode:
	default:
		return fmt.Errorf("an effect is %s", effectShape)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key, val := n.Content[i].Value, n.Content[i+1]
		if !containsString(effectKeys, key) {
			return fmt.Errorf("unknown key %q%s", key, suggest(key, effectKeys))
		}
		if val.Kind != yaml.ScalarNode || strings.TrimSpace(val.Value) == "" {
			return fmt.Errorf("%s takes one name, e.g. %s: qty", key, key)
		}
		v := strings.TrimSpace(val.Value)
		switch key {
		case "increase":
			e.Increase = v
		case "decrease":
			e.Decrease = v
		case "of":
			e.Of = v
		case "restore":
			e.Restore = v
		case "sum":
			e.Sum = v
		case "times":
			e.Times = v
		case "on":
			e.On = v
		case "starts":
			e.Starts = v
		}
	}
	stated := 0
	for _, v := range []string{e.Increase, e.Decrease, e.Restore, e.Sum, e.Starts} {
		if v != "" {
			stated++
		}
	}
	switch {
	case stated != 1:
		return fmt.Errorf("an effect states exactly one of increase, decrease, restore, sum or starts")
	case (e.Sum == "") != (e.Times == ""):
		return fmt.Errorf("sum and times go together: {sum: <list>.<qty>, times: <price field>}")
	case e.Of != "" && e.Increase == "" && e.Decrease == "":
		return fmt.Errorf("of goes with increase or decrease")
	case e.On != "" && e.Increase == "" && e.Decrease == "":
		return fmt.Errorf("on goes with increase or decrease")
	case e.On != "" && e.Of != "":
		return fmt.Errorf("on and of do not go together: of names the record whose lines move it, on the record that holds it")
	}
	return nil
}

func (e Effect) MarshalYAML() (any, error) {
	if e.Is != "" {
		return e.Is, nil
	}
	type plain Effect
	return plain(e), nil
}

func (e *Effect) String() string {
	if e.Is != "" {
		return e.Is
	}
	parts := []string{}
	for _, kv := range [][2]string{{"increase", e.Increase}, {"decrease", e.Decrease}, {"of", e.Of}, {"restore", e.Restore}, {"sum", e.Sum}, {"times", e.Times}, {"on", e.On}, {"starts", e.Starts}} {
		if kv[1] != "" {
			parts = append(parts, kv[0]+": "+kv[1])
		}
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func (es Effects) is(field, word string) bool {
	e := es[field]
	return e != nil && e.Is == word
}

func (es Effects) any(pred func(*Effect) bool) bool {
	for _, e := range es {
		if e != nil && pred(e) {
			return true
		}
	}
	return false
}

func (es Effects) increases() bool {
	return es.any(func(e *Effect) bool { return e.Increase != "" && e.Of == "" })
}

func (es Effects) perItem() bool {
	return es.any(func(e *Effect) bool { return e.Is == EffectPerItem })
}

func (es Effects) restores(state string) bool {
	return es.any(func(e *Effect) bool { return e.Restore != "" && SameState(e.Restore, state) })
}

func (es Effects) restoresAny() bool {
	return es.any(func(e *Effect) bool { return e.Restore != "" })
}

func SameState(a, b string) bool {
	a, b = strings.ToUpper(a), strings.ToUpper(b)
	return a == b || strings.HasSuffix(a, "_"+b) || strings.HasSuffix(b, "_"+a)
}

func quoteEffect(field string, e *Effect) string {
	return fmt.Sprintf("effects: {%s: %s}", field, e)
}

func suggest(name string, candidates []string) string {
	near := namecase.Closest(name, candidates, 1)
	for _, c := range candidates {
		if len(near) == 0 && (strings.HasPrefix(c, name+"_") || strings.HasSuffix(c, "_"+name)) {
			near = []string{c}
		}
	}
	if len(near) == 0 {
		return ""
	}
	return fmt.Sprintf(" (did you mean %q?)", near[0])
}

type effectSpec struct {
	field   string
	form    string
	sign    int64
	list    string
	qty     string
	idField string
	entity  string
	idPath  string
	of      string
	ofRPC   string
	ofPath  string
	price   string
	text    string
	qtyRef  *Ref
	qtyLit  *int64
}

func readBackNumber(lib *Library, cat *catalog.Catalog, rpc, field string) string {
	if lib == nil || cat == nil {
		return ""
	}
	rpcs := lib.RPCs()
	sort.Strings(rpcs)
	for _, reader := range rpcs {
		if !chain.IsReadOnlyCall(reader) {
			continue
		}
		c, ok := lib.Get(reader)
		rm, err := cat.Lookup(reader)
		if !ok || err != nil {
			continue
		}
		for _, name := range sortedFieldNames(c.Fields) {
			ref, err := ParseRef(c.Fields[name].From)
			if err != nil || strings.Contains(ref.Path, ".") || canonicalCall(cat, ref.RPC) != canonicalCall(cat, rpc) {
				continue
			}
			if at := numericAt(rm, field); at != "" {
				return at
			}
		}
	}
	return ""
}

func ancestorField(lib *Library, cat *catalog.Catalog, c *RPCContract, target string) string {
	for _, name := range sortedFieldNames(c.Fields) {
		if strings.Contains(name, ".") {
			continue
		}
		ref, ok := writeRef(c, name, cat)
		if !ok {
			continue
		}
		seen := map[string]bool{}
		queue := []string{ref.RPC}
		for depth := 0; len(queue) > 0 && depth < 8; depth++ {
			next := []string{}
			for _, rpc := range queue {
				if rpc == target {
					return name
				}
				if seen[rpc] {
					continue
				}
				seen[rpc] = true
				if pc, ok := lib.Get(rpc); ok {
					for _, f := range sortedFieldNames(pc.Fields) {
						if r, ok := writeRef(pc, f, cat); ok {
							next = append(next, r.RPC)
						}
					}
				}
			}
			queue = next
		}
	}
	return ""
}

func reachedCarrier(lib *Library, cat *catalog.Catalog, c *RPCContract, carries func(*catalog.Method) bool) string {
	rpcs := lib.RPCs()
	sort.Strings(rpcs)
	for _, rpc := range rpcs {
		m, err := cat.Lookup(rpc)
		if err != nil || chain.IsReadOnlyCall(rpc) || !carries(m) {
			continue
		}
		if ancestorField(lib, cat, c, m.FullName) != "" {
			return m.FullName
		}
	}
	return ""
}

func readerIDPath(lib *Library, cat *catalog.Catalog, rpc string) string {
	rpcs := lib.RPCs()
	sort.Strings(rpcs)
	for _, reader := range rpcs {
		c, ok := lib.Get(reader)
		if !ok || !chain.IsReadOnlyCall(reader) {
			continue
		}
		for _, name := range sortedFieldNames(c.Fields) {
			if ref, err := ParseRef(c.Fields[name].From); err == nil && canonicalCall(cat, ref.RPC) == rpc {
				return ref.Path
			}
		}
	}
	return ""
}

func numericAt(m *catalog.Method, field string) string {
	for _, f := range catalog.DescribeMessage(m.Output()).Fields {
		if f.Name == field && !f.Repeated && chain.IsNumericKind(f.Kind) {
			return f.Name
		}
	}
	for _, out := range catalog.DescribeMessage(m.Output()).Fields {
		if out.Kind != "message" || out.Repeated || out.Name == chain.EnvelopeField() {
			continue
		}
		for _, sf := range out.Fields {
			if sf.Name == field && !sf.Repeated && chain.IsNumericKind(sf.Kind) {
				return out.Name + "." + sf.Name
			}
		}
	}
	return ""
}

func numericNames(fields []*catalog.Field) []string {
	out := []string{}
	for _, f := range fields {
		if !f.Repeated && chain.IsNumericKind(f.Kind) {
			out = append(out, f.Name)
		}
		out = append(out, numericNames(f.Fields)...)
	}
	return out
}

func repeatedItems(fields []*catalog.Field) []string {
	out := []string{}
	for _, f := range fields {
		if f.Repeated && f.Kind == "message" && f.MapKey == "" {
			out = append(out, f.Name)
		}
	}
	return out
}

func repeatedLists(fields []*catalog.Field) []string {
	out := []string{}
	for _, f := range fields {
		if f.Repeated && f.MapKey == "" {
			out = append(out, f.Name)
		}
	}
	return out
}

func writeRef(c *RPCContract, name string, cat *catalog.Catalog) (Ref, bool) {
	f := c.Fields[name]
	if f == nil || f.From == "" {
		return Ref{}, false
	}
	ref, err := ParseRef(f.From)
	if err != nil || chain.IsReadOnlyCall(ref.RPC) {
		return Ref{}, false
	}
	ref.RPC = canonicalCall(cat, ref.RPC)
	return ref, true
}

func linePath(in []*catalog.Field, path string) (list, qty string, problem string) {
	segs := chain.SplitPath(path)
	if len(segs) != 2 {
		return "", "", fmt.Sprintf("%q is not <repeated field>.<number>", path)
	}
	lf := fieldByName(in, segs[0])
	if lf == nil || !lf.Repeated || lf.Kind != "message" {
		return "", "", fmt.Sprintf("%q is not a repeated field of the request%s", segs[0], suggest(segs[0], repeatedItems(in)))
	}
	qf := fieldByName(lf.Fields, segs[1])
	if qf == nil || qf.Repeated || !chain.IsNumericKind(qf.Kind) {
		return "", "", fmt.Sprintf("%q is not a number on each %s%s", segs[1], segs[0], suggest(segs[1], numericNames(lf.Fields)))
	}
	return lf.Name, qf.Name, ""
}

func lineEntity(c *RPCContract, in []*catalog.Field, list string, accept func(*catalog.Method) bool, cat *catalog.Catalog) (id, entity, idPath string) {
	lf := fieldByName(in, list)
	if lf == nil {
		return "", "", ""
	}
	for _, sub := range lf.Fields {
		ref, ok := writeRef(c, list+"."+sub.Name, cat)
		if !ok {
			continue
		}
		if em, err := cat.Lookup(ref.RPC); err == nil && accept(em) {
			return sub.Name, ref.RPC, ref.Path
		}
	}
	return "", "", ""
}

func resolveEffects(rpc string, c *RPCContract, lib *Library, cat *catalog.Catalog) ([]effectSpec, []string) {
	if c == nil || len(c.Effects) == 0 || cat == nil {
		return nil, nil
	}
	m, err := cat.Lookup(rpc)
	if err != nil {
		return nil, nil
	}
	in := catalog.DescribeMessage(m.Input()).Fields
	specs, problems := []effectSpec{}, []string{}
	keys := make([]string, 0, len(c.Effects))
	for k := range c.Effects {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	carries := func(field string) func(*catalog.Method) bool {
		return func(em *catalog.Method) bool {
			return numericAt(em, field) != "" || readBackNumber(lib, cat, em.FullName, field) != ""
		}
	}
	for _, k := range keys {
		e := c.Effects[k]
		if e == nil {
			continue
		}
		s := effectSpec{field: k, text: quoteEffect(k, e), sign: 1}
		fail := func(format string, args ...any) {
			problems = append(problems, fmt.Sprintf("effects.%s: ", k)+fmt.Sprintf(format, args...))
		}
		switch {
		case e.Is == EffectPerItem:
			if !containsString(repeatedLists(in), k) {
				what := "is not a field of the request"
				if _, ok := catalog.FieldAt(in, chain.SplitPath(k)); ok {
					what = "is not a list"
				}
				fail("per_item: %q %s%s", k, what, suggest(k, repeatedLists(in)))
				continue
			}
			s.form = EffectPerItem
		case e.Is == EffectZero:
			if numericAt(m, k) == "" && readBackNumber(lib, cat, m.FullName, k) == "" {
				fail("zero: %q is not a number this rpc answers with%s", k, suggest(k, answeredNumbers(m)))
				continue
			}
			s.form = EffectZero
		case e.Starts != "":
			if numericAt(m, k) == "" && readBackNumber(lib, cat, m.FullName, k) == "" {
				fail("starts: %q is not a number this rpc or a read of what it makes answers%s", k, suggest(k, answeredNumbers(m)))
				continue
			}
			if n, err := strconv.ParseInt(e.Starts, 10, 64); err != nil || n < 0 {
				if f := fieldByName(in, e.Starts); f == nil || f.Repeated || !chain.IsNumericKind(f.Kind) {
					fail("starts: %q is not a number of the request%s, nor a whole number", e.Starts, suggest(e.Starts, numericNames(in)))
					continue
				}
			}
			s.form = "starts"
		case e.Is == EffectNone || e.Restore != "":
			if !numericInCatalog(cat, k) {
				fail("%q is a number no rpc answers with%s", k, suggest(k, catalogNumbers(cat)))
				continue
			}
			s.form = EffectNone
			if e.Restore != "" {
				if states := statesNear(m, c, cat); len(states) > 0 && !statedState(e.Restore, states) {
					fail("restore: %q is not a state this rpc or the records it names answer with%s", e.Restore, suggest(e.Restore, states))
					continue
				}
				s.form = "restore"
			}
		case e.Sum != "":
			if numericAt(m, k) == "" {
				fail("sum: %q is not a number this rpc answers with%s", k, suggest(k, answeredNumbers(m)))
				continue
			}
			list, qty, problem := linePath(in, e.Sum)
			if problem != "" {
				fail("sum: %s", problem)
				continue
			}
			priced := func(em *catalog.Method) bool {
				f := fieldByName(catalog.DescribeMessage(em.Input()).Fields, e.Times)
				return f != nil && !f.Repeated && chain.IsNumericKind(f.Kind)
			}
			id, entity, idPath := lineEntity(c, in, list, priced, cat)
			if id == "" {
				fail("times: %q is not a number in the request of %s%s", e.Times, lineSources(c, in, list, cat), suggest(e.Times, lineNumbers(c, in, list, cat)))
				continue
			}
			s.form, s.list, s.qty, s.idField, s.entity, s.idPath, s.price = "total", list, qty, id, entity, idPath, e.Times
		default:
			path := e.Increase
			if e.Decrease != "" {
				path, s.sign = e.Decrease, -1
			}
			if e.On != "" {
				om, err := cat.Lookup(e.On)
				if err != nil {
					fail("on: %q names no rpc", e.On)
					continue
				}
				if !carries(k)(om) {
					fail("on: neither %s nor a read rpc wired to it with from: answers %s", shortRPC(om.FullName), k)
					continue
				}
				start := ancestorField(lib, cat, c, om.FullName)
				if start == "" {
					fail("on: no request field of %s reaches %s through from: wiring", shortRPC(m.FullName), shortRPC(om.FullName))
					continue
				}
				if strings.Contains(path, RefSeparator) {
					ref, err := ParseRef(path)
					qm, lerr := cat.Lookup(ref.RPC)
					if err != nil || lerr != nil {
						fail("%q names no rpc's request field (<rpc>->field)", path)
						continue
					}
					if f, ok := catalog.FieldAt(catalog.DescribeMessage(qm.Input()).Fields, chain.SplitPath(ref.Path)); !ok || f.Repeated || !chain.IsNumericKind(f.Kind) {
						fail("%q is not a number in the request of %s", ref.Path, shortRPC(qm.FullName))
						continue
					}
					ref.RPC = qm.FullName
					s.qtyRef = &ref
				} else if n, err := strconv.ParseInt(path, 10, 64); err == nil && n > 0 {
					s.qtyLit = &n
				} else if f := fieldByName(in, path); f == nil || f.Repeated || !chain.IsNumericKind(f.Kind) {
					fail("%q is not a number of the request%s, nor a whole number such as 1", path, suggest(path, numericNames(in)))
					continue
				} else {
					s.qty = f.Name
				}
				s.form, s.idField, s.entity, s.idPath = "on", start, om.FullName, readerIDPath(lib, cat, om.FullName)
				break
			}
			if e.Of != "" {
				ref, ok := writeRef(c, e.Of, cat)
				if !ok || strings.Contains(e.Of, ".") {
					fail("of: %q is not a request field wired with from: to another write%s", e.Of, suggest(e.Of, wiredWrites(c, cat)))
					continue
				}
				om, err := cat.Lookup(ref.RPC)
				oc, ok := lib.Get(ref.RPC)
				if err != nil || !ok {
					fail("of: %s has no contract to read its lines from", shortRPC(ref.RPC))
					continue
				}
				oin := catalog.DescribeMessage(om.Input()).Fields
				list, qty, problem := linePath(oin, path)
				if problem != "" {
					fail("%s of %s: %s", path, shortRPC(ref.RPC), problem)
					continue
				}
				id, entity, idPath := lineEntity(oc, oin, list, carries(k), cat)
				if id == "" {
					fail("no field of %s.%s is wired with from: to a record that answers %s", shortRPC(ref.RPC), list, k)
					continue
				}
				s.form, s.list, s.qty, s.idField, s.entity, s.idPath = "reserve", list, qty, id, entity, idPath
				s.of, s.ofRPC, s.ofPath = e.Of, ref.RPC, ref.Path
				break
			}
			if segs := chain.SplitPath(path); len(segs) == 2 {
				list, qty, problem := linePath(in, path)
				if problem != "" {
					fail("%s", problem)
					continue
				}
				id, entity, idPath := lineEntity(c, in, list, carries(k), cat)
				if id == "" {
					fail("no field of %s is wired with from: to a record that answers %s", list, k)
					continue
				}
				s.form, s.list, s.qty, s.idField, s.entity, s.idPath = "batch", list, qty, id, entity, idPath
				break
			}
			if strings.Contains(path, RefSeparator) {
				hint := ""
				if on := reachedCarrier(lib, cat, c, carries(k)); on != "" {
					hint = fmt.Sprintf(": here on: %s, reached up the from: wiring, whose read rpc answers %s", on, k)
				}
				fail("%q is another call's number, which only an effect with on: takes%s", path, hint)
				continue
			}
			qtyName := ""
			if n, err := strconv.ParseInt(path, 10, 64); err == nil && n > 0 {
				s.qtyLit = &n
			} else if f := fieldByName(in, path); f == nil || f.Repeated || !chain.IsNumericKind(f.Kind) {
				fail("%q is not a number of the request%s, nor a whole number such as 1", path, suggest(path, numericNames(in)))
				continue
			} else {
				qtyName = f.Name
			}
			for _, name := range sortedFieldNames(c.Fields) {
				if strings.Contains(name, ".") {
					continue
				}
				if ref, ok := writeRef(c, name, cat); ok {
					if em, err := cat.Lookup(ref.RPC); err == nil && carries(k)(em) {
						s.idField, s.entity, s.idPath = name, ref.RPC, ref.Path
						break
					}
				}
			}
			if on := reachedCarrier(lib, cat, c, carries(k)); s.idField == "" && on != "" {
				fail("no request field is wired with from: to a record that answers %s, but %s, reached up the from: wiring, has a "+
					"read rpc that does: name it with on: %s", k, shortRPC(on), on)
				continue
			}
			if s.idField == "" && numericAt(m, k) != "" {
				fail("%s answers %s, but no request field is wired with from: to a record a read rpc answers it for, so plan "+
					"cannot read the level before and after; keep this rule in summary: or a hand-written step", shortRPC(m.FullName), k)
				continue
			}
			if s.idField == "" {
				fail("no request field is wired with from: to a record that answers %s", k)
				continue
			}
			s.form, s.qty = "increase", qtyName
		}
		specs = append(specs, s)
	}
	return specs, problems
}

func wiredWrites(c *RPCContract, cat *catalog.Catalog) []string {
	out := []string{}
	for _, name := range sortedFieldNames(c.Fields) {
		if _, ok := writeRef(c, name, cat); ok && !strings.Contains(name, ".") {
			out = append(out, name)
		}
	}
	return out
}

func lineNumbers(c *RPCContract, in []*catalog.Field, list string, cat *catalog.Catalog) []string {
	out := []string{}
	lf := fieldByName(in, list)
	if lf == nil {
		return out
	}
	for _, sub := range lf.Fields {
		if ref, ok := writeRef(c, list+"."+sub.Name, cat); ok {
			if em, err := cat.Lookup(ref.RPC); err == nil {
				out = append(out, numericNames(catalog.DescribeMessage(em.Input()).Fields)...)
			}
		}
	}
	return out
}

func lineSources(c *RPCContract, in []*catalog.Field, list string, cat *catalog.Catalog) string {
	names := []string{}
	if lf := fieldByName(in, list); lf != nil {
		for _, sub := range lf.Fields {
			if ref, ok := writeRef(c, list+"."+sub.Name, cat); ok {
				names = append(names, fmt.Sprintf("%s (which %s.%s is wired from:)", shortRPC(ref.RPC), list, sub.Name))
			}
		}
	}
	if len(names) == 0 {
		return "a record any field of " + list + " is wired from:"
	}
	return strings.Join(names, " or ")
}

func catalogNumbers(cat *catalog.Catalog) []string {
	out := []string{}
	for _, m := range cat.Methods() {
		out = append(out, numericNames(catalog.DescribeMessage(m.Output()).Fields)...)
	}
	return out
}

func numericInCatalog(cat *catalog.Catalog, name string) bool {
	return containsString(catalogNumbers(cat), name)
}

func enumValues(fields []*catalog.Field) []string {
	out := []string{}
	for _, f := range fields {
		if len(f.EnumValues) > 1 {
			for full, short := range enumShort(f.EnumValues) {
				out = append(out, full, short)
			}
		}
		out = append(out, enumValues(f.Fields)...)
	}
	sort.Strings(out)
	return out
}

func statesNear(m *catalog.Method, c *RPCContract, cat *catalog.Catalog) []string {
	out := enumValues(catalog.DescribeMessage(m.Output()).Fields)
	for _, name := range wiredWrites(c, cat) {
		ref, _ := writeRef(c, name, cat)
		if em, err := cat.Lookup(ref.RPC); err == nil {
			out = append(out, enumValues(catalog.DescribeMessage(em.Output()).Fields)...)
		}
	}
	return out
}

func statedState(state string, states []string) bool {
	for _, s := range states {
		if strings.EqualFold(s, state) {
			return true
		}
	}
	return false
}

func EffectProblems(lib *Library, cat *catalog.Catalog) []Issue {
	issues := []Issue{}
	if lib == nil || cat == nil {
		return issues
	}
	for _, o := range lib.Overlays {
		for _, rpc := range sortedRPCNames(o.RPCs) {
			m, err := cat.Lookup(rpc)
			if err != nil {
				continue
			}
			_, problems := resolveEffects(m.FullName, o.RPCs[rpc], lib, cat)
			for _, pr := range problems {
				field, msg, _ := strings.Cut(pr, ": ")
				issues = append(issues, Issue{Domain: o.Domain, RPC: rpc, Field: field, Severity: SeverityError, Message: msg})
			}
		}
	}
	return issues
}

func effectsTodo(m *catalog.Method, all []*catalog.Method) string {
	idOf := func(fields []*catalog.Field) (string, []Producer) {
		for _, f := range fields {
			if IsEntityIDField(f.Name) && !f.Repeated {
				if producers := ProducersOf(f.Name, all, m.FullName); len(producers) > 0 {
					return f.Name, producers
				}
			}
		}
		return "", nil
	}
	number := func(fields []*catalog.Field) string {
		first := ""
		for _, f := range fields {
			if f.Repeated || !chain.IsNumericKind(f.Kind) || idLike(f.Name) || chain.IsTimestampName(f.Name) {
				continue
			}
			if isQuantityName(f.Name) {
				return f.Name
			}
			if first == "" {
				first = f.Name
			}
		}
		return first
	}
	in := catalog.DescribeMessage(m.Input()).Fields
	path, producers := "", []Producer(nil)
	if id, prods := idOf(in); id != "" && number(in) != "" {
		path, producers = number(in), prods
	}
	for _, f := range in {
		if path == "" && f.Repeated && f.Kind == "message" {
			if id, prods := idOf(f.Fields); id != "" && number(f.Fields) != "" {
				path, producers = f.Name+"."+number(f.Fields), prods
			}
		}
	}
	if path == "" {
		return ""
	}
	moved := "<number>"
	for _, pm := range all {
		if pm.FullName != producers[0].RPC {
			continue
		}
		asked := map[string]bool{}
		for _, name := range numericNames(catalog.DescribeMessage(pm.Input()).Fields) {
			asked[name] = true
		}
		kept := []string{}
		for _, name := range answeredNumbers(pm) {
			if !asked[name] && !idLike(name) && !IsVerdictFieldName(name) && !containsString(kept, name) {
				kept = append(kept, name)
			}
		}
		carried := numericNames(append(catalog.DescribeMessage(m.Input()).Fields, catalog.DescribeMessage(m.Output()).Fields...))
		if len(kept) == 1 && containsString(carried, kept[0]) {
			moved = kept[0]
		}
	}
	return fmt.Sprintf("%s: what this write does to %s: none | {increase: %s} | {decrease: %s} | ...; see GRAMMAR effects",
		TodoMarker, moved, path, path)
}

func answeredNumbers(m *catalog.Method) []string {
	out := []string{}
	for _, f := range catalog.DescribeMessage(m.Output()).Fields {
		if f.Kind == "message" && !f.Repeated && f.Name != chain.EnvelopeField() {
			for _, sf := range f.Fields {
				if !sf.Repeated && chain.IsNumericKind(sf.Kind) {
					out = append(out, sf.Name)
				}
			}
		} else if !f.Repeated && chain.IsNumericKind(f.Kind) {
			out = append(out, f.Name)
		}
	}
	return out
}

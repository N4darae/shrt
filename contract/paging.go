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

var lastPageEmpty = regexp.MustCompile(`(?i)\b(?:when|while|if|only when)\s+(?:more|further|others?|another page)\b|\bempty\s+(?:on|for|at|when|after)\s+the\s+last\b|\bno more\b`)

type pageFields struct {
	size, token, next string
}

func pagingFields(m *catalog.Method) (pageFields, bool) {
	var pf pageFields
	for _, f := range catalog.DescribeMessage(m.Input()).Fields {
		if f.Repeated || f.MapKey != "" {
			continue
		}
		words := strings.ToLower(strings.Join(namecase.Words(f.Name), " "))
		switch {
		case f.Kind == "string" && IsPagingFieldName(f.Name) && pf.token == "":
			pf.token = f.Name
		case chain.IsNumericKind(f.Kind) && pf.size == "" && (strings.Contains(words, "page size") || words == "limit" ||
			strings.Contains(words, "per page") || strings.Contains(words, "max results")):
			pf.size = f.Name
		}
	}
	for _, f := range catalog.DescribeMessage(m.Output()).Fields {
		if f.Kind == "string" && !f.Repeated && IsPagingFieldName(f.Name) {
			pf.next = f.Name
			break
		}
	}
	return pf, pf.size != "" && pf.token != "" && pf.next != ""
}

func listedInOrder(st *chain.Step, listPath string) (string, []any) {
	at := map[int]any{}
	field, end := "", -1
	for _, e := range st.Expect {
		rest, ok := strings.CutPrefix(e.Path, listPath+".")
		if !ok {
			continue
		}
		index, sub, nested := strings.Cut(rest, ".")
		i, err := strconv.Atoi(index)
		if err != nil {
			continue
		}
		switch {
		case !nested && e.Exists != nil && !*e.Exists:
			end = i
		case nested && e.Equals != nil && !strings.Contains(sub, ".") && (field == "" || field == sub):
			field, at[i] = sub, e.Equals
		}
	}
	if end < 0 || len(at) != end {
		return "", nil
	}
	out := make([]any, end)
	for i := range out {
		v, ok := at[i]
		if !ok {
			return "", nil
		}
		out[i] = v
	}
	return field, out
}

func (p *Plan) probePaging(lib *Library, isTarget func(*chain.Step) bool) {
	for _, st := range append([]*chain.Step{}, p.Chain.Steps...) {
		if !isTarget(st) || !chain.IsReadOnlyCall(st.Call) || effectOutcome(st) != outcomeSuccess {
			continue
		}
		m, err := p.cat.Lookup(st.Call)
		if err != nil {
			continue
		}
		list := repeatedMessageField(m)
		if list == nil {
			continue
		}
		pf, ok := pagingFields(m)
		if !ok {
			continue
		}
		field, ids := listedInOrder(st, list.Name)
		if len(ids) < orderedItems {
			continue
		}
		c, _ := lib.Get(canonicalCall(p.cat, st.Call))
		stated := c != nil && lastPageEmpty.MatchString(c.Exports[pf.next])
		p.addPageWalk(st, m, list.Name, field, ids, pf, stated)
	}
}

func (p *Plan) addPageWalk(st *chain.Step, m *catalog.Method, listPath, field string, ids []any, pf pageFields, stated bool) {
	size := len(ids) - 1
	page := func(suffix, token string) *chain.Step {
		probe := copyStep(st, p.freeStepID(st.ID+"_"+suffix))
		probe.Export = nil
		setBodyPath(probe.Body, pf.size, strconv.Itoa(size))
		setBodyPath(probe.Body, pf.token, token)
		probe.Expect = SuccessExpectation(m)
		return probe
	}
	first := page("page_1", "")
	for i := 0; i < size; i++ {
		first.Expect = append(first.Expect, chain.Expectation{Path: fmt.Sprintf("%s.%d.%s", listPath, i, field), Equals: ids[i]})
	}
	first.Expect = append(first.Expect,
		chain.Expectation{Path: fmt.Sprintf("%s.%d", listPath, size), Exists: boolPtr(false)},
		chain.Expectation{Path: pf.next, NotEmpty: true})
	first.Description = fmt.Sprintf("as %s, %d at a time: the first %d in the order %s lists them, and a %s for the rest.", st.ID, size, size, st.ID, pf.next)
	second := page("page_2", "${"+first.ID+"."+pf.next+"}")
	second.Expect = append(second.Expect,
		chain.Expectation{Path: fmt.Sprintf("%s.0.%s", listPath, field), Equals: ids[size]},
		chain.Expectation{Path: listPath + ".1", Exists: boolPtr(false)})
	second.Description = fmt.Sprintf("the page after %s: only the last one %s lists, none repeated from the first page.", first.ID, st.ID)
	if stated {
		second.Expect = append(second.Expect, chain.Expectation{Path: pf.next, Equals: ""})
		second.Description += fmt.Sprintf(" Nothing remains, so no %s.", pf.next)
	}
	if p.paged == nil {
		p.paged = map[string]string{}
	}
	p.paged[st.ID] = pf.next
	p.insertAfter(st.ID, second)
	p.insertAfter(st.ID, first)
	p.note("step %s: %s pages by %s and %s, so %s asks for %d at a time and %s follows its %s: each of the %d listed on exactly one page, in order",
		st.ID, shortRPC(st.Call), pf.size, pf.token, first.ID, size, second.ID, pf.next, len(ids))
}

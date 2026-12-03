package contract

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/N4darae/shrt/catalog"
	"github.com/N4darae/shrt/chain"
	"github.com/N4darae/shrt/namecase"
)

var (
	denialReason = regexp.MustCompile(`(?i)permission|forbidden|denied|notallowed|unauthori[sz]ed|role|privilege|notadmin`)
	denialWhen   = regexp.MustCompile(`(?i)(?:caller|user|principal|token|account)[^.;]*\b(?:role|permission|privilege|admin)|does not (?:hold|have)[^.;]*\b(?:role|permission)|\bnot allowed\b|\bforbidden\b`)
	unauthWord   = regexp.MustCompile(`(?i)unauthenticated|missing token|no token|invalid token|expired token|not logged in`)
	profileChars = regexp.MustCompile(`[^A-Za-z0-9_]+`)
)

const invalidProfile = "invalid"

func refusalFor(m *catalog.Method, f Failure) []chain.Expectation {
	if f.ConnectCode != "" && f.Code == 0 {
		return []chain.Expectation{{Path: "transport.code", Equals: f.ConnectCode}}
	}
	out, _ := refusalExpectations(m, f)
	return out
}

func denialFailure(lib *Library, rpc string) (Failure, bool) {
	failures := lib.AllFailures(rpc)
	for _, f := range failures {
		if !isUnauthenticated(f) && (denialReason.MatchString(f.Reason) || f.ConnectCode == "permission_denied") {
			return f, true
		}
	}
	for _, f := range failures {
		if !isUnauthenticated(f) && denialWhen.MatchString(f.When) {
			return f, true
		}
	}
	return Failure{}, false
}

func isUnauthenticated(f Failure) bool {
	return f.ConnectCode == "unauthenticated" || unauthWord.MatchString(f.Reason) || strings.EqualFold(f.Reason, "Unauthenticated")
}

func unauthFailure(lib *Library, rpc string) (Failure, bool) {
	for _, f := range lib.AllFailures(rpc) {
		if isUnauthenticated(f) {
			return f, true
		}
	}
	return Failure{}, false
}

func holdsRole(profile string, roles []string) bool {
	for _, r := range roles {
		if namecase.Fold(profile) == namecase.Fold(r) {
			return true
		}
	}
	return false
}

func (p *Plan) isLogin(call string) bool {
	full := canonicalCall(p.cat, call)
	for _, l := range p.opts.Logins {
		if canonicalCall(p.cat, l) == full {
			return true
		}
	}
	return false
}

func (p *Plan) sendsNoToken(call string) bool {
	return p.isLogin(call) || p.opts.SkipAuth != nil && p.opts.SkipAuth(canonicalCall(p.cat, call))
}

func (p *Plan) probeDenials(lib *Library, isTarget func(*chain.Step) bool) {
	if !p.opts.Auth {
		return
	}
	tokenDone := map[string]bool{}
	for _, st := range append([]*chain.Step{}, p.Chain.Steps...) {
		if !isTarget(st) || p.sendsNoToken(st.Call) || st.SkipAuth {
			continue
		}
		m, err := p.cat.Lookup(st.Call)
		if err != nil {
			continue
		}
		group := []*chain.Step{}
		said := []string{}
		if c, ok := lib.Get(st.Call); ok && !m.ServerStreaming && len(c.RequiresRole) > 0 && !c.DeclaresNoRole() && !IsTodo(strings.Join(c.RequiresRole, " ")) {
			f, found := denialFailure(lib, st.Call)
			for _, prof := range p.opts.Profiles {
				if prof == st.Auth || prof == invalidProfile || prof == "default" || holdsRole(prof, c.RequiresRole) {
					continue
				}
				probe := p.probeCopy(lib, st, "as_"+strings.ToLower(profileChars.ReplaceAllString(prof, "_")))
				probe.Auth = prof
				roles := strings.Join(c.RequiresRole, " or ")
				if found {
					probe.Expect = refusalFor(m, f)
					probe.Description = fmt.Sprintf("as %s, who does not hold %s, refused with %s.", prof, roles, f.Label())
				} else {
					probe.Expect = []chain.Expectation{{Path: chain.EnvelopePath(), NotEqual: chain.EnvelopeOK()}}
					probe.Description = fmt.Sprintf("as %s, who does not hold %s, refused.", prof, roles)
					p.note("step %s: its contract requires %s but declares no failure for a caller without it (a reason such "+
						"as PermissionDenied, or a when: naming the role), so %s asserts only that it was refused: declare it and plan again",
						st.ID, roles, probe.ID)
				}
				group = append(group, probe)
				said = append(said, fmt.Sprintf("%s calls it as profile %s, assumed not to hold %s (its name is not the role's)", probe.ID, prof, roles))
			}
		}
		for _, prof := range p.opts.Profiles {
			if probe, why := p.anotherOwnerProbe(lib, st, m, prof); probe != nil {
				group = append(group, probe)
				said = append(said, why)
				if own, why := p.ownRecordProbe(lib, st, m, prof); len(own) > 0 {
					group = append(group, own...)
					said = append(said, why)
				}
			}
		}
		if rpc := canonicalCall(p.cat, st.Call); !tokenDone[rpc] {
			tokenDone[rpc] = true
			expect := []chain.Expectation{{Path: "transport.code", Equals: "unauthenticated"}}
			how := "Connect unauthenticated, which no failure in its contract declares (declare one with connect_code: unauthenticated in the domain-level failures:, or once with scope: all in any overlay to share it with every domain)"
			if f, found := unauthFailure(lib, st.Call); found {
				expect = refusalFor(m, f)
				how = f.Label()
			}
			without := p.probeCopy(lib, st, "without_token")
			without.SkipAuth, without.Auth = true, ""
			without.Expect = append([]chain.Expectation{}, expect...)
			without.Description = "with no token at all, refused before the handler runs."
			bad := p.probeCopy(lib, st, "with_bad_token")
			bad.Auth = invalidProfile
			bad.Expect = append([]chain.Expectation{}, expect...)
			bad.Description = "with a token the backend never issued, refused before the handler runs."
			group = append(group, without, bad)
			said = append(said, fmt.Sprintf("%s and %s send no token and a token never issued, expecting %s; each target rpc "+
				"gets one pair, and 'shrt contract status -gaps' lists rpcs no chain probes this way", without.ID, bad.ID, how))
		}
		if len(group) == 0 {
			continue
		}
		if chain.IsReadOnlyCall(st.Call) || m.ServerStreaming {
			p.Chain.Steps = append(p.Chain.Steps, group...)
			p.note("step %s: %s", st.ID, strings.Join(said, "; "))
			continue
		}
		p.Chain.Steps = append(p.Chain.Steps, p.guardUnchanged(lib, group, st.ID+"_denied")...)
		p.note("step %s: %s; each is a write that must change nothing, so the reads around them assert the state it touches unchanged",
			st.ID, strings.Join(said, "; "))
	}
}

func (p *Plan) probeCopy(lib *Library, st *chain.Step, suffix string) *chain.Step {
	probe := copyStep(st, p.freeStepID(st.ID+"_"+suffix))
	probe.Export = nil
	if !chain.IsReadOnlyCall(st.Call) && !p.streams(st) {
		p.freshen(lib, probe)
	}
	return probe
}

func (p *Plan) anotherOwnerProbe(lib *Library, st *chain.Step, m *catalog.Method, prof string) (*chain.Step, string) {
	if m.ServerStreaming {
		return nil, ""
	}
	refusal, owner := p.ownedByAnother(lib, st, prof)
	if refusal == nil {
		return nil, ""
	}
	who := strings.Join(namecase.Words(prof), " ")
	probe := p.probeCopy(lib, st, "as_another_"+strings.Join(namecase.Words(prof), "_"))
	probe.Auth = prof
	probe.Expect = refusalOf(m, *refusal)
	probe.Description = fmt.Sprintf("as profile %s, on what belongs to %s, another %s: refused with %s.", prof, owner, who, refusal.Label())
	return probe, fmt.Sprintf("%s repeats it as profile %s on what belongs to %s, which the plan made, so it is another %s's (%s), expecting %s",
		probe.ID, prof, owner, who, strings.TrimSpace(refusal.When), refusal.Label())
}

func (p *Plan) ownedByAnother(lib *Library, st *chain.Step, prof string) (*Failure, string) {
	if lib == nil || prof == st.Auth || prof == invalidProfile || prof == "default" {
		return nil, ""
	}
	words := namecase.Words(prof)
	if len(words) == 0 {
		return nil, ""
	}
	who := regexp.QuoteMeta(strings.Join(words, " "))
	owned := regexp.MustCompile(`(?i)\ban?\s+` + who + `\b.*\banother\s+` + who + `\b`)
	var refusal *Failure
	for _, f := range lib.AllFailures(st.Call) {
		if probeable(f) && owned.MatchString(f.When) {
			refusal = &f
			break
		}
	}
	if refusal == nil {
		return nil, ""
	}
	for _, s := range p.Chain.Steps {
		if s.Auth == prof && !isRefusalStep(s) && !itemRefused(s, 0) {
			return nil, ""
		}
	}
	for _, x := range p.touchedEntities(st) {
		if xm, err := p.cat.Lookup(x.Call); err == nil && answersID(xm, strings.Join(words, "_")+"_id") {
			return refusal, x.ID
		}
	}
	return nil, ""
}

var anotherOf = regexp.MustCompile(`(?i)\banother\s+([a-z][a-z_]*)`)

func ownerWho(when string) string {
	for _, m := range anotherOf.FindAllStringSubmatchIndex(when, -1) {
		who := strings.TrimSuffix(strings.TrimSuffix(when[m[2]:m[3]], "s"), "'")
		if regexp.MustCompile(`(?i)\ban?\s+` + regexp.QuoteMeta(who) + `\b`).MatchString(when[:m[0]]) {
			return strings.ToLower(who)
		}
	}
	return ""
}

func (p *Plan) noteMissingOwner(st *chain.Step, f Failure) bool {
	who := ownerWho(f.When)
	if who == "" || !probeable(f) {
		return false
	}
	for _, prof := range p.opts.Profiles {
		if namecase.Equal(prof, who) {
			return false
		}
	}
	p.gap("step %s: %s is for a %s acting on another %s's record (%s), and no auth profile is named %s: add auth.profiles.%s, "+
		"logging in as an existing %s or with setup: naming a chain that registers one, and plan again, and the plan repeats %s "+
		"as that profile on what it made for another %s", st.ID, f.Label(), who, who, strings.TrimSpace(f.When), who, who, who, st.ID, who)
	return true
}

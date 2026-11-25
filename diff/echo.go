package diff

import (
	"sort"
	"strings"

	"github.com/N4darae/shrt/pathmask"
)

const minRenamedID = 4

type comparedStep struct {
	id        string
	want, got any
	sent      any
	mask      *pathmask.Masker
	moves     map[string]listMove
}

func idRenames(pairs []idPair) [][2]string {
	forward := map[string]string{}
	reverse := map[string]string{}
	order := []string{}
	for _, p := range pairs {
		w, okW := p.want.(string)
		g, okG := p.got.(string)
		if !okW || !okG || p.unproven {
			continue
		}
		if _, ok := forward[w]; ok {
			continue
		}
		if _, ok := reverse[g]; ok {
			continue
		}
		forward[w], reverse[g] = g, w
		order = append(order, w)
	}
	out := [][2]string{}
	for _, w := range order {
		if g := forward[w]; w != g && len(w) >= minRenamedID {
			out = append(out, [2]string{w, g})
		}
	}
	return out
}

func renamer(pairs [][2]string) *renaming {
	seen := map[string]string{}
	conflict := map[string]bool{}
	for _, p := range pairs {
		if p[0] == p[1] || p[0] == "" {
			continue
		}
		if prev, ok := seen[p[0]]; ok && prev != p[1] {
			conflict[p[0]] = true
			continue
		}
		seen[p[0]] = p[1]
	}
	olds := make([]string, 0, len(seen))
	for o := range seen {
		if !conflict[o] {
			olds = append(olds, o)
		}
	}
	if len(olds) == 0 {
		return nil
	}
	sort.Slice(olds, func(i, j int) bool {
		if len(olds[i]) != len(olds[j]) {
			return len(olds[i]) > len(olds[j])
		}
		return olds[i] < olds[j]
	})
	return &renaming{olds: olds, to: seen}
}

type renaming struct {
	olds []string
	to   map[string]string
}

func (r *renaming) Replace(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if o := r.tokenAt(s, i); o != "" {
			b.WriteString(r.to[o])
			i += len(o)
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func (r *renaming) tokenAt(s string, i int) string {
	for _, o := range r.olds {
		end := i + len(o)
		if strings.HasPrefix(s[i:], o) && (i == 0 || !wordByte(s[i-1]) || !wordByte(o[0])) &&
			(end == len(s) || !wordByte(s[end]) || !wordByte(o[len(o)-1])) {
			return o
		}
	}
	return ""
}

func wordByte(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func walkRenamedText(steps []comparedStep, r *renaming, visit func(step, path, want, got, renamed string)) {
	if r == nil {
		return
	}
	for _, st := range steps {
		var rec func(want, got any, path string)
		rec = func(want, got any, path string) {
			if path != "" && st.mask != nil && underMask(st.mask, path) {
				return
			}
			switch w := want.(type) {
			case map[string]any:
				g, ok := got.(map[string]any)
				if !ok {
					return
				}
				for _, k := range sortedKeys(w, g) {
					wv, inW := w[k]
					gv, inG := g[k]
					if inW && inG {
						rec(wv, gv, pathmask.Join(path, k))
					}
				}
			case []any:
				g, ok := got.([]any)
				if !ok {
					return
				}
				for i := range min(len(w), len(g)) {
					rec(w[i], g[i], pathmask.Join(path, pathmask.IndexKey(i)))
				}
			case string:
				g, ok := got.(string)
				if !ok || renameable(path, w, g) {
					return
				}
				if renamed := r.Replace(w); renamed != w {
					at, _ := alignedPaths(path, st.moves)
					visit(st.id, pathOr(at), w, g, renamed)
				}
			}
		}
		rec(st.want, st.got, "")
	}
}

func splitEchoes(changes []Change, steps []comparedStep, pairs [][2]string) (kept, echoed []Change) {
	kept, echoed, _ = splitStaleEchoes(changes, steps, pairs)
	return kept, echoed
}

func splitStaleEchoes(changes []Change, steps []comparedStep, pairs [][2]string) (kept, echoed, stale []Change) {
	echo := map[string]bool{}
	walkRenamedText(steps, renamer(pairs), func(step, path, want, got, renamed string) {
		switch {
		case want != got && renamed == got:
			echo[step+" "+path] = true
		case want == got:
			stale = append(stale, Change{Step: step, Path: path, Kind: KindChanged, Want: renamed, Got: got,
				Detail: "still the confirmed run's value although this run sent another fixture name or got another id; an echo of this run's input reads as want"})
		}
	})
	if len(echo) == 0 {
		return changes, nil, stale
	}
	kept = changes[:0:0]
	for _, c := range changes {
		if c.Kind == KindChanged && echo[c.Step+" "+c.Path] {
			echoed = append(echoed, c)
			continue
		}
		kept = append(kept, c)
	}
	return kept, echoed, stale
}

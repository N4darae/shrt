package diff

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/N4darae/shrt/namecase"
	"github.com/N4darae/shrt/pathmask"
)

func blankValue(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		if t == "" {
			return true
		}
		if n, err := strconv.ParseFloat(t, 64); err == nil {
			return n == 0
		}
		if at, err := time.Parse(time.RFC3339Nano, t); err == nil {
			return at.IsZero() || at.Unix() == 0
		}
		return false
	case float64:
		return t == 0
	case int:
		return t == 0
	case int64:
		return t == 0
	case json.Number:
		n, err := t.Float64()
		return err == nil && n == 0
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	}
	return false
}

func quantity(path string, v any) bool {
	leaf := path[strings.LastIndex(path, ".")+1:]
	if namecase.IDNamed(leaf) {
		return false
	}
	switch t := v.(type) {
	case float64, int, int64, json.Number:
		return true
	case string:
		_, err := strconv.ParseInt(t, 10, 64)
		return err == nil
	}
	return false
}

func valueVanished(c Change) bool {
	if c.Kind != KindLength && (quantity(c.Path, c.Want) && (c.Kind == KindMissing || quantity(c.Path, c.Got)) ||
		quantity(c.Path, c.Got) && c.Kind == KindUnexpected) {
		return false
	}
	var wantBlank, gotBlank bool
	switch c.Kind {
	case KindMissing:
		wantBlank, gotBlank = blankValue(c.Want), true
	case KindUnexpected:
		wantBlank, gotBlank = true, blankValue(c.Got)
	case KindChanged, KindType, KindLength:
		wantBlank, gotBlank = blankValue(c.Want), blankValue(c.Got)
	default:
		return false
	}
	return wantBlank != gotBlank
}

func vanishedUnderMask(m *pathmask.Masker, c Change) bool {
	return valueVanished(c) && m.Masks(c.Path)
}

func hidingPattern(m *pathmask.Masker, path string, leaf bool) string {
	segs := strings.Split(path, ".")
	limit := len(segs)
	if !leaf {
		limit--
	}
	for i := limit; i > 0; i-- {
		prefix := strings.Join(segs[:i], ".")
		for _, p := range m.Patterns() {
			if pathmask.NewMasker([]string{p}).Masks(prefix) {
				return p
			}
		}
	}
	return ""
}

func vanishedDetail(m *pathmask.Masker, c Change, was, now string) string {
	pattern := hidingPattern(m, c.Path, true)
	if valueVanishedNow(c) {
		return fmt.Sprintf("under volatile pattern %s, which tolerates a changed value but not a lost one: %s had a value, %s has none", pattern, was, now)
	}
	return fmt.Sprintf("under volatile pattern %s, which tolerates a changed value but not a new one: %s had none, %s has a value", pattern, was, now)
}

func valueVanishedNow(c Change) bool {
	return c.Kind == KindMissing || (c.Kind != KindUnexpected && blankValue(c.Got))
}

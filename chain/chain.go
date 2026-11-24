package chain

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/N4darae/shrt/namecase"
)

const APIVersion = "shrt/v1"

type Chain struct {
	APIVersion  string         `yaml:"apiVersion" json:"apiVersion"`
	Name        string         `yaml:"name" json:"name"`
	Description string         `yaml:"description,omitempty" json:"description,omitempty"`
	Vars        map[string]any `yaml:"vars,omitempty" json:"vars,omitempty"`
	Volatile    []string       `yaml:"volatile,omitempty" json:"volatile,omitempty"`
	Unordered   []string       `yaml:"unordered,omitempty" json:"unordered,omitempty"`
	Redact      []string       `yaml:"redact,omitempty" json:"redact,omitempty"`
	Steps       []*Step        `yaml:"steps" json:"steps"`
	KeptRed     []Pin          `yaml:"kept_red,omitempty" json:"kept_red,omitempty"`

	SourcePath string `yaml:"-" json:"-"`
}

type Step struct {
	ID          string            `yaml:"id" json:"id"`
	Description string            `yaml:"description,omitempty" json:"description,omitempty"`
	Call        string            `yaml:"call" json:"call"`
	Body        map[string]any    `yaml:"body,omitempty" json:"body,omitempty"`
	Headers     map[string]string `yaml:"headers,omitempty" json:"headers,omitempty"`
	Expect      []Expectation     `yaml:"expect,omitempty" json:"expect,omitempty"`
	Export      map[string]string `yaml:"export,omitempty" json:"export,omitempty"`
	Auth        string            `yaml:"auth,omitempty" json:"auth,omitempty"`
	SkipAuth    bool              `yaml:"skip_auth,omitempty" json:"skip_auth,omitempty"`
	AuthToken   string            `yaml:"auth_token,omitempty" json:"auth_token,omitempty"`
	AllowFail   bool              `yaml:"allow_fail,omitempty" json:"allow_fail,omitempty"`
	Volatile    []string          `yaml:"volatile,omitempty" json:"volatile,omitempty"`
	Unordered   []string          `yaml:"unordered,omitempty" json:"unordered,omitempty"`
	Wait        string            `yaml:"wait,omitempty" json:"wait,omitempty"`
}

const MaxWait = 10 * time.Minute

func (s *Step) WaitFor() (time.Duration, error) {
	if strings.TrimSpace(s.Wait) == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(strings.TrimSpace(s.Wait))
	if err != nil {
		return 0, fmt.Errorf("wait %q is not a duration such as 25s or 2m", s.Wait)
	}
	if d <= 0 {
		return 0, fmt.Errorf("wait %q must be longer than zero", s.Wait)
	}
	if d > MaxWait {
		return 0, fmt.Errorf("wait %q is longer than the %s a step may wait", s.Wait, MaxWait)
	}
	return d, nil
}

type Pin struct {
	Step string  `yaml:"step" json:"step"`
	Path string  `yaml:"path" json:"path"`
	Got  *string `yaml:"got,omitempty" json:"got,omitempty"`
}

func (c *Chain) Step(id string) (*Step, bool) {
	for _, s := range c.Steps {
		if s.ID == id {
			return s, true
		}
	}
	return nil, false
}

func (c *Chain) Normalize() error {
	if c.APIVersion == "" {
		c.APIVersion = APIVersion
	}
	if c.APIVersion != APIVersion {
		return fmt.Errorf("unsupported apiVersion %q, want %q", c.APIVersion, APIVersion)
	}
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("chain name is required")
	}
	if !slugName.MatchString(c.Name) {
		return fmt.Errorf("chain name %q: use lowercase letters, digits, - and _ only, since it names the chain's run and safe spot files (for example %q)", c.Name, slugOf(c.Name))
	}
	if len(c.Steps) == 0 {
		return fmt.Errorf("chain %q has no steps", c.Name)
	}
	seen := map[string]bool{}
	for i, s := range c.Steps {
		if s == nil {
			return fmt.Errorf("step %d is empty", i+1)
		}
		if strings.TrimSpace(s.Call) == "" {
			return fmt.Errorf("step %d: call is required", i+1)
		}
		if s.ID == "" {
			s.ID = defaultStepID(s.Call, i)
		}
		if seen[s.ID] {
			return fmt.Errorf("duplicate step id %q", s.ID)
		}
		if _, err := s.WaitFor(); err != nil {
			return fmt.Errorf("step %q: %w", s.ID, err)
		}
		if err := s.checkAuthToken(); err != nil {
			return fmt.Errorf("step %q: %w", s.ID, err)
		}
		seen[s.ID] = true
	}
	return c.checkKeptRed()
}

func (c *Chain) checkKeptRed() error {
	for i, k := range c.KeptRed {
		s, ok := c.Step(k.Step)
		if !ok {
			return fmt.Errorf("kept_red[%d]: no step %q in this chain", i, k.Step)
		}
		found := false
		for _, e := range s.Expect {
			if namecase.Equal(e.Path, k.Path) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("kept_red[%d]: step %q has no expectation on path %q, so it can never fail there", i, k.Step, k.Path)
		}
	}
	if problems := c.RedactedPinProblems(c.Redact); len(problems) > 0 {
		return fmt.Errorf("%s", problems[0])
	}
	return nil
}

func defaultStepID(call string, i int) string {
	name := call
	if idx := strings.LastIndex(call, "/"); idx >= 0 {
		name = call[idx+1:]
	}
	return fmt.Sprintf("%s_%d", toSnake(name), i+1)
}

func toSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r + 32)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

var slugName = regexp.MustCompile(`^[a-z0-9_]([a-z0-9_-]*[a-z0-9_])?$`)

func slugOf(name string) string {
	return strings.Trim(regexp.MustCompile(`[^a-z0-9_-]+`).ReplaceAllString(strings.ToLower(name), "-"), "-")
}

func (s *Step) checkAuthToken() error {
	t := strings.TrimSpace(s.AuthToken)
	switch {
	case t == "":
		return nil
	case s.Auth != "" || s.SkipAuth:
		return fmt.Errorf("auth_token sends a token an earlier step received, so it cannot go with auth or skip_auth")
	case !wholeRef(t):
		return fmt.Errorf("auth_token must be one reference to a token an earlier step received, like ${patient_login.access_token}, " +
			"never the token itself, which would be committed with the chain")
	}
	return nil
}

func wholeRef(s string) bool {
	m := refPattern.FindStringIndex(s)
	return m != nil && m[0] == 0 && m[1] == len(s)
}

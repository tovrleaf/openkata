package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/tovrleaf/openkata/internal/sandbox"
)

// UsageFile is the name of the file in the spec folder that holds the
// figures of a work item.
const UsageFile = "usage.json"

// UsageTokens counts tokens in the JSON of usage.json.
type UsageTokens struct {
	Input      int `json:"input"`
	Output     int `json:"output"`
	CacheWrite int `json:"cache_write"`
	CacheRead  int `json:"cache_read"`
}

func (t *UsageTokens) add(o sandbox.Tokens) {
	t.Input += o.Input
	t.Output += o.Output
	t.CacheWrite += o.CacheWrite
	t.CacheRead += o.CacheRead
}

// Sum is the number of tokens of all four kinds.
func (t UsageTokens) Sum() int {
	return t.Input + t.Output + t.CacheWrite + t.CacheRead
}

// ModelFigures is what one model used.
type ModelFigures struct {
	Tokens UsageTokens `json:"tokens"`
	Cost   float64     `json:"cost_usd"`
}

// RoleFigures is what the jobs of one role used.
type RoleFigures struct {
	Jobs   int         `json:"jobs"`
	Tokens UsageTokens `json:"tokens"`
	Cost   float64     `json:"cost_usd"`
}

// Usage is the figures of every job of a work item, the content of
// usage.json.
type Usage struct {
	Spec    int                     `json:"spec"`
	Jobs    int                     `json:"jobs"`
	Seconds float64                 `json:"seconds"`
	Tokens  UsageTokens             `json:"tokens"`
	Cost    float64                 `json:"cost_usd"`
	Models  map[string]ModelFigures `json:"models"`
	Roles   map[string]RoleFigures  `json:"roles"`
	Notes   []string                `json:"notes"`
}

// usageNotes are the notes written into every usage.json.
var usageNotes = []string{
	"cost_usd is what the tokens would cost at API list prices. A subscription is not billed by it.",
	"The planning session runs on the host and is not counted.",
	"Eval jobs count in tokens but not in cost_usd.",
}

// ComputeUsage totals jobs for spec number spec, and splits them by
// model and by role.
func ComputeUsage(spec int, jobs []Job) Usage {
	u := Usage{
		Spec:   spec,
		Models: map[string]ModelFigures{},
		Roles:  map[string]RoleFigures{},
		Notes:  usageNotes,
	}
	for _, j := range jobs {
		u.Jobs++
		u.Seconds += j.Seconds
		u.Tokens.add(j.Tokens)
		u.Cost += j.Cost
		r := u.Roles[j.Role]
		r.Jobs++
		r.Tokens.add(j.Tokens)
		r.Cost += j.Cost
		u.Roles[j.Role] = r
		for name, m := range j.Models {
			f := u.Models[name]
			f.Tokens.add(m.Tokens)
			f.Cost += m.Cost
			u.Models[name] = f
		}
	}
	return u
}

var dateSuffix = regexp.MustCompile(`-\d{8}$`)

// modelName turns claude-opus-5-5-20260101 into Opus 5.5.
func modelName(id string) string {
	id = dateSuffix.ReplaceAllString(strings.TrimPrefix(id, "claude-"), "")
	parts := strings.Split(id, "-")
	var family, version []string
	for _, p := range parts {
		if _, err := strconv.Atoi(p); err == nil {
			version = append(version, p)
		} else if len(version) == 0 {
			family = append(family, p)
		} else {
			family = append(family, p)
		}
	}
	for i, w := range family {
		family[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	name := strings.Join(family, " ")
	if len(version) > 0 {
		name += " " + strings.Join(version, ".")
	}
	return name
}

// ModelsText gives each model's share of the cost, largest first, as
// "Opus 5.5 64% · Sonnet 5.5 36%". With no cost, the share is of
// tokens. It is empty when no model has either.
func ModelsText(u Usage) string {
	type share struct {
		id string
		v  float64
	}
	var shares []share
	var total float64
	for id, m := range u.Models {
		shares = append(shares, share{id, m.Cost})
		total += m.Cost
	}
	if total <= 0 {
		shares, total = nil, 0
		for id, m := range u.Models {
			v := float64(m.Tokens.Sum())
			shares = append(shares, share{id, v})
			total += v
		}
	}
	if total <= 0 {
		return ""
	}
	sort.Slice(shares, func(i, j int) bool {
		if shares[i].v != shares[j].v {
			return shares[i].v > shares[j].v
		}
		return shares[i].id < shares[j].id
	})
	var out []string
	for _, s := range shares {
		out = append(out, fmt.Sprintf("%s %d%%", modelName(s.id), int(s.v/total*100+0.5)))
	}
	return strings.Join(out, " · ")
}

var specFolder = regexp.MustCompile(`^(\d{4})-`)

// CommitUsage writes usage.json in specDir from the jobs of state, and
// commits that file alone. specDir is relative to root, or absolute.
// It makes no commit when the file did not change.
func CommitUsage(root, specDir, state string) error {
	m := specFolder.FindStringSubmatch(filepath.Base(specDir))
	if m == nil {
		return fmt.Errorf("usage: %s is not a numbered spec folder", specDir)
	}
	n, _ := strconv.Atoi(m[1])
	jobs, err := Jobs(state)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(ComputeUsage(n, jobs), "", "  ")
	if err != nil {
		return err
	}
	dir := specDir
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	if err := os.WriteFile(filepath.Join(dir, UsageFile), append(data, '\n'), 0o644); err != nil {
		return err
	}
	rel, err := filepath.Rel(root, filepath.Join(dir, UsageFile))
	if err != nil {
		return err
	}
	g := Git{root}
	status, err := g.Run("status", "--porcelain", "--", rel)
	if err != nil {
		return err
	}
	if status == "" {
		return nil
	}
	if _, err := g.Run("add", "--", rel); err != nil {
		return err
	}
	_, err = g.Run("commit", "-q", "-m", "chore(specs): record the usage of "+m[1], "--", rel)
	return err
}

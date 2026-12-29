package templates

import (
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
)

// SplitTags splits a comma-separated tags string into trimmed slices.
func SplitTags(tags string) []string {
	if tags == "" {
		return nil
	}
	parts := strings.Split(tags, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// TagClass returns a CSS class based on the tag prefix.
func TagClass(tag string) string {
	prefix, _, _ := strings.Cut(tag, ":")
	switch prefix {
	case "tool":
		return "badge badge-orange"
	case "language":
		return "badge badge-purple"
	default:
		return "badge badge-green"
	}
}

// FirstSentence returns text up to and including the first period.
func FirstSentence(s string) string {
	if i := strings.Index(s, "."); i >= 0 {
		return s[:i+1]
	}
	return s
}

// AfterFirstSentence returns text after the first period.
func AfterFirstSentence(s string) string {
	if i := strings.Index(s, "."); i >= 0 {
		return strings.TrimSpace(s[i+1:])
	}
	return ""
}

// treeNode represents a file or directory in the tree.
type treeNode struct {
	name     string
	path     string
	children []*treeNode
	isDir    bool
}

// buildFileTree generates HTML for a file tree with connectors.
func buildFileTree(files []string) string {
	root := &treeNode{isDir: true}
	for _, f := range files {
		parts := strings.Split(f, "/")
		insertNode(root, parts, f)
	}
	sortTree(root)
	var sb strings.Builder
	for i, child := range root.children {
		isLast := i == len(root.children)-1
		renderNode(&sb, child, "", isLast)
	}
	return sb.String()
}

func insertNode(parent *treeNode, parts []string, fullPath string) {
	if len(parts) == 0 {
		return
	}
	name := parts[0]
	var child *treeNode
	for _, c := range parent.children {
		if c.name == name {
			child = c
			break
		}
	}
	if child == nil {
		child = &treeNode{name: name}
		if len(parts) > 1 {
			child.isDir = true
			child.path = path.Join(path.Dir(fullPath), name)
		} else {
			child.path = fullPath
		}
		parent.children = append(parent.children, child)
	}
	if len(parts) > 1 {
		child.isDir = true
		insertNode(child, parts[1:], fullPath)
	}
}

func sortTree(node *treeNode) {
	sort.Slice(node.children, func(i, j int) bool {
		// Directories first, then alphabetical
		if node.children[i].isDir != node.children[j].isDir {
			return node.children[i].isDir
		}
		return node.children[i].name < node.children[j].name
	})
	for _, c := range node.children {
		if c.isDir {
			sortTree(c)
		}
	}
}

// fileID converts a filepath to a valid HTML id.
func fileID(path string) string {
	id := strings.ReplaceAll(path, "/", "-")
	id = strings.ReplaceAll(id, ".", "-")
	return id
}

func renderNode(sb *strings.Builder, node *treeNode, prefix string, isLast bool) {
	connector := "├── "
	if isLast {
		connector = "└── "
	}
	if node.isDir {
		sb.WriteString(fmt.Sprintf(`<details class="file-tree-dir"><summary><span class="file-tree-prefix">%s%s</span><span class="file-tree-dirname">%s/</span></summary>`, prefix, connector, node.name))
		childPrefix := prefix + "│   "
		if isLast {
			childPrefix = prefix + "    "
		}
		for i, child := range node.children {
			childIsLast := i == len(node.children)-1
			renderNode(sb, child, childPrefix, childIsLast)
		}
		sb.WriteString("</details>")
	} else {
		sb.WriteString(fmt.Sprintf(`<div class="file-tree-file"><span class="file-tree-prefix">%s%s</span><a class="file-tree-link" href="#file-%s">%s</a></div>`, prefix, connector, fileID(node.path), node.name))
	}
}

// SkillTabs returns the tab definitions for a skill detail page.
func SkillTabs(skill ArtifactDetail) []TabDef {
	tabs := []TabDef{{"overview", "Overview"}, {"files", "Files"}}
	if skill.Rationale != "" {
		tabs = append(tabs, TabDef{"rationale", "Rationale"})
	}
	tabs = append(tabs, TabDef{"changelog", "Changelog"})
	if HasBenchmarksTab(skill) {
		tabs = append(tabs, TabDef{"benchmarks", "Benchmarks"})
	}
	if skill.Acknowledgments != "" {
		tabs = append(tabs, TabDef{"acknowledgments", "Acknowledgments"})
	}
	return tabs
}

// ScenarioBarClass returns CSS classes for the scenario color bar.
func ScenarioBarClass(score int) string {
	switch {
	case score >= 95:
		return "scenario-bar scenario-bar--green"
	case score >= 70:
		return "scenario-bar scenario-bar--yellow"
	default:
		return "scenario-bar scenario-bar--red"
	}
}

// ModelLabel returns the name a model is shown under: its label, or a name
// made from its ID when the report has no label.
func ModelLabel(m BenchmarkModel) string {
	if m.Label != "" {
		return m.Label
	}
	return TokenModelLabel(m.ID)
}

// ModelIcon returns the static path of the icon shown before a model's
// name, or "" when its maker has none.
func ModelIcon(m BenchmarkModel) string {
	if strings.HasPrefix(m.ID, "claude-") {
		return "img/claude-icon.svg"
	}
	return ""
}

// HasBenchmarksTab reports whether a skill has any result for the
// Benchmarks tab: effectiveness, a quality score, a token cost or a
// security scan.
func HasBenchmarksTab(skill ArtifactDetail) bool {
	return len(skill.Models) > 0 || skill.TesslScore > 0 || skill.Tokens != nil || skill.Security != nil
}

// SecurityBandLabel names a security band for people, such as "Low risk"
// for LOW.
func SecurityBandLabel(band string) string {
	switch band {
	case "LOW":
		return "Low risk"
	case "MEDIUM":
		return "Medium risk"
	case "HIGH":
		return "High risk"
	case "CRITICAL":
		return "Critical risk"
	}
	return "Unknown risk"
}

// SecurityBandClass is the CSS modifier that colors a band: low is green,
// medium yellow, and high and critical red.
func SecurityBandClass(band string) string {
	switch band {
	case "LOW":
		return "security-band--low"
	case "MEDIUM":
		return "security-band--medium"
	}
	return "security-band--high"
}

// SecurityTitle is the tooltip of a band, such as
// "Risk 0/100, SkillSpector 2.14.0".
func SecurityTitle(s SecurityScan) string {
	return fmt.Sprintf("Risk %d/100, %s %s", s.Score, s.Scanner, s.ScannerVersion)
}

// SecurityFindingURL links to the line of a finding in the Files tab of
// the same page, such as #files:references-git-hooks-md:L11. The tab
// shows the version that was scanned. A finding without a line links to
// the file.
func SecurityFindingURL(f SecurityFinding) string {
	u := "#files:" + fileID(f.File)
	if f.Line > 0 {
		u += fmt.Sprintf(":L%d", f.Line)
	}
	return u
}

// ScannerURL is the project page of a security scanner, or "" for one
// the site does not know.
func ScannerURL(scanner string) string {
	if scanner == "SkillSpector" {
		return "https://github.com/NVIDIA/SkillSpector"
	}
	return ""
}

// SeverityLabel shows a severity such as HIGH as "High".
func SeverityLabel(severity string) string {
	if severity == "" {
		return ""
	}
	return severity[:1] + strings.ToLower(severity[1:])
}

// LLMVerdictLabel says what the LLM stage made of a finding.
func LLMVerdictLabel(verdict string) string {
	switch verdict {
	case "confirmed":
		return "Confirmed"
	case "disagreed":
		return "Disagreed"
	case "low-confidence", "uncertain":
		return "Unsure"
	}
	return "Not reviewed"
}

// TokenWarnAbove is the activation count above which it is shown as a
// warning. Anthropic suggests keeping SKILL.md under about 5,000 tokens.
const TokenWarnAbove = 5000

// FormatTokens shows a token count: as is below 1,000, and from 1,000 on
// rounded to one decimal with a k, such as 1.9k.
func FormatTokens(n int) string {
	if n < 1000 {
		return strconv.Itoa(n)
	}
	return strconv.FormatFloat(float64(n)/1000, 'f', 1, 64) + "k"
}

// TokenModelLabel names the model that counted the tokens, such as
// Sonnet 5.5 for claude-sonnet-5-5. An ID it cannot read is shown as is.
func TokenModelLabel(id string) string {
	rest, ok := strings.CutPrefix(id, "claude-")
	if !ok {
		return id
	}
	family, version, ok := strings.Cut(rest, "-")
	if !ok || family == "" {
		return id
	}
	return strings.ToUpper(family[:1]) + family[1:] + " " + strings.ReplaceAll(version, "-", ".")
}

// entryScores returns the figures of a list entry.
func entryScores(s SkillEntry) ScoreFigures {
	f := ScoreFigures{TesslScore: s.TesslScore, Security: s.Security, Tokens: s.Tokens}
	if s.HasBenchmarks {
		f.Newest = &s.Newest
	}
	return f
}

// detailScores returns the figures of a skill page. The models come
// newest first.
func detailScores(d ArtifactDetail) ScoreFigures {
	f := ScoreFigures{TesslScore: d.TesslScore, Security: d.Security, Tokens: d.Tokens}
	if len(d.Models) > 0 {
		f.Newest = &d.Models[0]
	}
	return f
}

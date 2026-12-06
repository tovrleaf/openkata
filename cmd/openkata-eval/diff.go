package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FileEntry holds a file path and its content.
type FileEntry struct {
	Path    string
	Content string
	// Before is the original content of a modified file.
	Before string
}

// DiffSummary describes workspace changes.
type DiffSummary struct {
	Added    []FileEntry
	Modified []FileEntry
	Deleted  []string
}

// snapshotDir reads all files recursively into a map of relative path → content.
func snapshotDir(dir string) (map[string]string, error) {
	files := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		files[rel] = string(data)
		return nil
	})
	return files, err
}

// computeDiff produces a DiffSummary from before and after snapshots.
func computeDiff(before, after map[string]string) DiffSummary {
	var diff DiffSummary

	for path, content := range after {
		prev, existed := before[path]
		if !existed {
			diff.Added = append(diff.Added, FileEntry{Path: path, Content: content})
		} else if content != prev {
			diff.Modified = append(diff.Modified, FileEntry{Path: path, Content: content, Before: prev})
		}
	}

	for path := range before {
		if _, exists := after[path]; !exists {
			diff.Deleted = append(diff.Deleted, path)
		}
	}

	sort.Slice(diff.Added, func(i, j int) bool { return diff.Added[i].Path < diff.Added[j].Path })
	sort.Slice(diff.Modified, func(i, j int) bool { return diff.Modified[i].Path < diff.Modified[j].Path })
	sort.Strings(diff.Deleted)

	return diff
}

// formatDiffForJudge formats agent stdout and diff for the judge's context.
func formatDiffForJudge(stdout string, diff DiffSummary) string {
	var sb strings.Builder

	sb.WriteString("## Agent Output\n\n")
	sb.WriteString(stdout)
	sb.WriteString("\n\n## Workspace Changes\n\n")

	if len(diff.Added) > 0 {
		sb.WriteString("### Added Files\n\n")
		for _, f := range diff.Added {
			sb.WriteString(fmt.Sprintf("**%s**\n```\n%s\n```\n\n", f.Path, f.Content))
		}
	}

	if len(diff.Modified) > 0 {
		sb.WriteString("### Modified Files\n\n")
		for _, f := range diff.Modified {
			sb.WriteString(fmt.Sprintf("**%s**\n\nChanges:\n```diff\n%s```\n\nNew contents:\n```\n%s\n```\n\n",
				f.Path, unifiedDiff(f.Path, f.Before, f.Content), f.Content))
		}
	}

	if len(diff.Deleted) > 0 {
		sb.WriteString("### Deleted Files\n\n")
		for _, p := range diff.Deleted {
			sb.WriteString(fmt.Sprintf("- %s\n", p))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// diffContext is the number of unchanged lines shown around each change.
const diffContext = 3

// unifiedDiff returns a unified diff of before and after, with
// diffContext lines of context, or "" if they are equal. Lines are
// matched with a longest common subsequence, which is quick enough for
// the files scenarios use.
func unifiedDiff(path, before, after string) string {
	if before == after {
		return ""
	}
	a, b := splitLines(before), splitLines(after)
	ops := diffLines(a, b)

	var sb strings.Builder
	fmt.Fprintf(&sb, "--- a/%s\n+++ b/%s\n", path, path)
	for start := 0; start < len(ops); {
		// Find the next change.
		for start < len(ops) && ops[start].kind == ' ' {
			start++
		}
		if start == len(ops) {
			break
		}
		lo := max(0, start-diffContext)
		// Extend the hunk while changes are close enough to share context.
		end, lastChange := start, start
		for end < len(ops) {
			if ops[end].kind != ' ' {
				lastChange = end
			} else if end-lastChange > 2*diffContext {
				break
			}
			end++
		}
		hi := min(len(ops), lastChange+diffContext+1)
		writeHunk(&sb, ops[lo:hi])
		start = hi
	}
	return sb.String()
}

type diffOp struct {
	kind         byte // ' ', '-' or '+'
	line         string
	aLine, bLine int // 1-based line numbers before and after
}

// diffLines turns a into b with the fewest deleted and added lines.
func diffLines(a, b []string) []diffOp {
	// lcs[i][j] is the length of the longest common subsequence of a[i:] and b[j:].
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var ops []diffOp
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			ops = append(ops, diffOp{' ', a[i], i + 1, j + 1})
			i++
			j++
		case j < len(b) && (i == len(a) || lcs[i][j+1] > lcs[i+1][j]):
			ops = append(ops, diffOp{'+', b[j], i + 1, j + 1})
			j++
		default:
			ops = append(ops, diffOp{'-', a[i], i + 1, j + 1})
			i++
		}
	}
	return ops
}

func writeHunk(sb *strings.Builder, ops []diffOp) {
	aStart, bStart, aLen, bLen := 0, 0, 0, 0
	for _, op := range ops {
		if op.kind != '+' {
			if aLen == 0 {
				aStart = op.aLine
			}
			aLen++
		}
		if op.kind != '-' {
			if bLen == 0 {
				bStart = op.bLine
			}
			bLen++
		}
	}
	// An empty side starts at the line before, as in diff -u.
	if aLen == 0 {
		aStart = ops[0].aLine - 1
	}
	if bLen == 0 {
		bStart = ops[0].bLine - 1
	}
	fmt.Fprintf(sb, "@@ -%s +%s @@\n", hunkRange(aStart, aLen), hunkRange(bStart, bLen))
	for _, op := range ops {
		sb.WriteByte(op.kind)
		if strings.HasSuffix(op.line, "\n") {
			sb.WriteString(op.line)
		} else {
			sb.WriteString(op.line + "\n\\ No newline at end of file\n")
		}
	}
}

func hunkRange(start, n int) string {
	if n == 1 {
		return fmt.Sprint(start)
	}
	return fmt.Sprintf("%d,%d", start, n)
}

// splitLines splits s into lines that keep their line breaks. The last
// line has none if s does not end with one.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.SplitAfter(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

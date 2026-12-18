package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tovrleaf/openkata/internal/measurements"
	"github.com/tovrleaf/openkata/internal/settings"
)

// check fails when a skill has a release pending without its
// measurements. A release is pending when the version in the frontmatter
// has no tag, or, with base set, when its tag is not in base yet: a
// release is tagged on its branch before the merge. That version then
// needs a quality file and a token file, each with the hash of its
// SKILL.md, and a security file with the hash of its shipped files: the
// tag's when it is tagged, else the working tree's. A
// skill released in base is not checked: edits between releases are
// measured at the next one.
//
// A skill with evals released since base also needs a current eval
// report for evals.model in openkata.yaml: its newest report must hold
// the content_sha256 of the skill's files in the working tree. Released
// since base means its version differs from the one in base, or, with
// no base, that the release is pending. A tag alone does not count, so
// a stray tag outside base asks for no eval. A skill that changed since
// base and is not released only gets a note when its report is not
// current. check calls no model and needs no credentials.
func check(root, base string, out io.Writer) error {
	// No harness runs here, so any harness name is accepted.
	s, _, err := settings.Load(root, nil)
	if err != nil {
		return err
	}
	model := s.Evals.Model
	paths, err := filepath.Glob(filepath.Join(root, "skills", "*", "SKILL.md"))
	if err != nil {
		return err
	}
	var problems []string
	pending := 0
	for _, p := range paths {
		dir := filepath.Dir(p)
		name := filepath.Base(dir)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		version := measurements.FrontmatterVersion(data)
		if version == "" {
			problems = append(problems, fmt.Sprintf("%s: SKILL.md has no metadata.version", name))
			continue
		}
		tag := "skills/" + name + "/v" + version
		isTagged := tagged(root, tag)
		pendingRelease := !isTagged || (base != "" && !inBase(root, tag, base))
		if hasEvals(dir) {
			released := pendingRelease && (base == "" || versionAt(root, base, name) != version)
			if p, err := checkEval(root, base, dir, name, version, model, released, out); err != nil {
				return err
			} else if p != "" {
				problems = append(problems, p)
			}
		}
		if !pendingRelease {
			continue
		}
		pending++
		// A tagged release is measured as tagged: later edits wait for the
		// next release, and make quality and make tokens record the tag's text.
		if isTagged {
			cmd := exec.Command("git", "show", tag+":skills/"+name+"/SKILL.md")
			cmd.Dir = root
			if data, err = cmd.Output(); err != nil {
				return fmt.Errorf("reading SKILL.md at %s: %w", tag, err)
			}
		}
		hash := measurements.Hash(data)
		skill := "skills/" + name
		if q, ok := measurements.QualityFor(dir, version); !ok {
			problems = append(problems, fmt.Sprintf("%s %s: no quality score. Review it, then run make quality %s SCORE=<n>", name, version, skill))
		} else if q.SkillSHA256 != hash {
			problems = append(problems, fmt.Sprintf("%s %s: SKILL.md changed after its review. Review it again, then run make quality %s SCORE=<n>", name, version, skill))
		}
		if tk, ok := measurements.TokensFor(dir, version); !ok {
			problems = append(problems, fmt.Sprintf("%s %s: no token count. Run make tokens %s", name, version, skill))
		} else if tk.SkillSHA256 != hash {
			problems = append(problems, fmt.Sprintf("%s %s: SKILL.md changed after its token count. Run make tokens %s", name, version, skill))
		}
		// The security scan covers every shipped file, not only SKILL.md.
		shippedAt := ""
		if isTagged {
			shippedAt = tag
		}
		shipped, err := shippedHash(dir, shippedAt)
		if err != nil {
			return err
		}
		if sec, ok := measurements.SecurityFor(dir, version); !ok {
			problems = append(problems, fmt.Sprintf("%s %s: no security scan. Run make security %s", name, version, skill))
		} else if sec.ShippedSHA256 != shipped {
			problems = append(problems, fmt.Sprintf("%s %s: its shipped files changed after its security scan. Run make security %s", name, version, skill))
		}
	}
	if len(problems) > 0 {
		return errors.New("measurements missing for a release:\n  " + strings.Join(problems, "\n  "))
	}
	fmt.Fprintf(out, "Measurements are in place for %d pending release(s).\n", pending)
	return nil
}

// checkEval returns the problem with the eval report of a released
// skill, or "". For a skill that is not released but changed since
// base, it prints a note when the report is not current.
func checkEval(root, base, dir, name, version, model string, released bool, out io.Writer) (string, error) {
	if !released && (base == "" || !changedSince(root, base, "skills/"+name)) {
		return "", nil
	}
	current, report, err := measurements.EvalCurrent(dir, model)
	if err != nil || current {
		return "", err
	}
	if !released {
		fmt.Fprintf(out, "Note: %s changed since %s and has no current eval report for %s. Its release will need one: make eval-local skills/%s MODEL=%s\n", name, base, model, name, model)
		return "", nil
	}
	why := "no eval report"
	if report != "" {
		why = "its newest eval report is not for the files now"
	}
	return fmt.Sprintf("%s %s: %s for %s. Run make eval-local skills/%s MODEL=%s", name, version, why, model, name, model), nil
}

// versionAt returns the version in the skill's SKILL.md at commit, or
// "" when the skill is not there.
func versionAt(root, commit, name string) string {
	cmd := exec.Command("git", "show", commit+":skills/"+name+"/SKILL.md")
	cmd.Dir = root
	data, err := cmd.Output()
	if err != nil {
		return ""
	}
	return measurements.FrontmatterVersion(data)
}

// hasEvals reports whether the skill in dir has an eval scenario.
func hasEvals(dir string) bool {
	m, _ := filepath.Glob(filepath.Join(dir, "evals", "scenario-*", "task.md"))
	return len(m) > 0
}

// changedSince reports whether anything under path differs between base
// and the working tree.
func changedSince(root, base, path string) bool {
	cmd := exec.Command("git", "diff", "--quiet", base, "--", path)
	cmd.Dir = root
	return cmd.Run() != nil
}

// inBase reports whether the commit of tag is in base.
func inBase(root, tag, base string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", "refs/tags/"+tag, base)
	cmd.Dir = root
	return cmd.Run() == nil
}

func tagged(root, tag string) bool {
	cmd := exec.Command("git", "rev-parse", "-q", "--verify", "refs/tags/"+tag)
	cmd.Dir = root
	return cmd.Run() == nil
}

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
)

// check fails when a skill has a release pending without its
// measurements. A release is pending when the version in the frontmatter
// has no tag, or, with base set, when its tag is not in base yet: a
// release is tagged on its branch before the merge. That version then
// needs a quality file and a token file, each with the hash of its
// SKILL.md: the tag's when it is tagged, else the working tree's. A skill released in base is not checked: edits between
// releases are measured at the next one. It calls no model and needs no
// credentials.
func check(root, base string, out io.Writer) error {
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
		if isTagged && (base == "" || inBase(root, tag, base)) {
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
	}
	if len(problems) > 0 {
		return errors.New("measurements missing for a release:\n  " + strings.Join(problems, "\n  "))
	}
	fmt.Fprintf(out, "Measurements are in place for %d pending release(s).\n", pending)
	return nil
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

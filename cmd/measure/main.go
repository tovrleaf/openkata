// Command measure records and checks the measurements of a skill version:
// its quality score, its token counts and its security scan. See
// specs/0035-skill-token-cost, specs/0042-skill-security-score and
// internal/measurements.
//
//	measure quality [-at <tag>] skills/<name> <score>
//	measure tokens [-at <tag>] [skills/<name> ...]
//	measure security [-at <tag>] [skills/<name> ...]
//	measure check [-base <rev>]
//	measure shipped [-at <tag>] skills/<name> <dir>
//	measure changed <base>
//
// It runs from the root of the repository.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tovrleaf/openkata/internal/measurements"
)

const usage = `usage:
  measure quality [-at <tag>] skills/<name> <score>
  measure tokens [-at <tag>] [skills/<name> ...]
  measure security [-at <tag>] [skills/<name> ...]
  measure check [-base <rev>]
  measure shipped [-at <tag>] skills/<name> <dir>
  measure changed <base>`

// now is the clock that names the files, replaced in tests.
var now = time.Now

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "quality":
		at, rest := atFlag(rest)
		if len(rest) != 2 {
			return errors.New(usage)
		}
		return recordQuality(rest[0], rest[1], at, out)
	case "tokens":
		at, rest := atFlag(rest)
		return recordTokens(rest, at, out)
	case "security":
		at, rest := atFlag(rest)
		return recordSecurity(rest, at, out)
	case "shipped":
		at, rest := atFlag(rest)
		if len(rest) != 2 {
			return errors.New(usage)
		}
		return copyShipped(rest[0], rest[1], at, out)
	case "changed":
		if len(rest) != 1 {
			return errors.New(usage)
		}
		return printChanged(".", rest[0], out)
	case "check":
		base := ""
		if len(rest) == 2 && (rest[0] == "-base" || rest[0] == "--base") {
			base, rest = rest[1], nil
		}
		if len(rest) != 0 {
			return errors.New(usage)
		}
		return check(".", base, out)
	}
	return fmt.Errorf("unknown command %q\n%s", cmd, usage)
}

// atFlag takes "-at <tag>" or "--at <tag>" from the front of args. An
// empty tag, as make passes when AT is unset, means none.
func atFlag(args []string) (string, []string) {
	if len(args) >= 2 && (args[0] == "-at" || args[0] == "--at") {
		return args[1], args[2:]
	}
	return "", args
}

// skillSource is the SKILL.md being measured and the version it records.
type skillSource struct {
	name    string
	dir     string
	content []byte
	version string
}

// loadSkill reads the SKILL.md of skillDir from the working tree, or from
// tag when it is set. A tag may be given as v1.0.0 or in full, as
// skills/<name>/v1.0.0. The version comes from the frontmatter, or from
// the tag.
func loadSkill(skillDir, tag string) (skillSource, error) {
	skillDir = filepath.Clean(skillDir)
	name, err := skillName(skillDir)
	if err != nil {
		return skillSource{}, err
	}
	src := skillSource{name: name, dir: skillDir}

	if tag == "" {
		data, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
		if err != nil {
			return skillSource{}, err
		}
		src.content = data
		src.version = measurements.FrontmatterVersion(data)
		if src.version == "" {
			return skillSource{}, fmt.Errorf("%s/SKILL.md: %w", skillDir, errNoVersion)
		}
		// A file for a released version must measure the released text.
		released := "skills/" + name + "/v" + src.version
		if tagged(".", released) {
			if old, err := exec.Command("git", "show", released+":skills/"+name+"/SKILL.md").Output(); err == nil && !bytes.Equal(old, data) {
				return skillSource{}, &changedSinceTagError{skill: skillDir, tag: "v" + src.version}
			}
		}
		return src, nil
	}

	tag, err = skillTag(name, tag)
	if err != nil {
		return skillSource{}, err
	}
	data, err := exec.Command("git", "show", tag+":skills/"+name+"/SKILL.md").Output()
	if err != nil {
		return skillSource{}, fmt.Errorf("reading SKILL.md at %s: %w", tag, err)
	}
	src.content = data
	src.version = strings.TrimPrefix(tag, "skills/"+name+"/v")
	return src, nil
}

var errNoVersion = errors.New("no metadata.version in the frontmatter")

// changedSinceTagError says that SKILL.md names a released version but
// differs from that release.
type changedSinceTagError struct{ skill, tag, what string }

func (e *changedSinceTagError) Error() string {
	what := e.what
	if what == "" {
		what = "SKILL.md"
	}
	return fmt.Sprintf("%s: %s changed since %s but keeps its version. Add AT=%s to measure the release, or bump the version", e.skill, what, e.tag, e.tag)
}

// writeFile writes v as a new measurement file of kind for the skill and
// returns its path.
func writeFile(skillDir, kind string, v any) (string, error) {
	dir := filepath.Join(skillDir, "evals", kind)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, measurements.FileName(now()))
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s already exists", path)
	}
	return path, os.WriteFile(path, append(data, '\n'), 0o644)
}

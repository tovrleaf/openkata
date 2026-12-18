package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tovrleaf/openkata/internal/measurements"
)

// copyShipped writes the files a user installs with the skill in skillDir
// under dest/<name>, from tag when it is set. The security scan reads this
// copy, so it never sees the eval fixtures.
func copyShipped(skillDir, dest, tag string, out io.Writer) error {
	name, err := skillName(skillDir)
	if err != nil {
		return err
	}
	if tag, err = skillTag(name, tag); err != nil {
		return err
	}
	files, err := measurements.Shipped(skillDir, tag)
	if err != nil {
		return err
	}
	target := filepath.Join(dest, name)
	if _, err := os.Stat(target); err == nil {
		return fmt.Errorf("%s already exists", target)
	}
	for _, f := range files {
		p := filepath.Join(target, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, f.Data, 0o644); err != nil {
			return err
		}
	}
	fmt.Fprintln(out, target)
	return nil
}

// skillName returns the name of a skill folder given as skills/<name>.
func skillName(skillDir string) (string, error) {
	skillDir = filepath.Clean(skillDir)
	name := filepath.Base(skillDir)
	if filepath.Dir(skillDir) != "skills" || name == "" || name == "." {
		return "", fmt.Errorf("%s: not a skill folder, want skills/<name>", skillDir)
	}
	return name, nil
}

// skillTag returns tag in full, as skills/<name>/v1.0.0. It may be given
// as v1.0.0. An empty tag stays empty.
func skillTag(name, tag string) (string, error) {
	if tag == "" {
		return "", nil
	}
	if !strings.Contains(tag, "/") {
		tag = "skills/" + name + "/" + tag
	}
	if !strings.HasPrefix(tag, "skills/"+name+"/v") {
		return "", fmt.Errorf("tag %s is not a tag of %s", tag, name)
	}
	return tag, nil
}

// printChanged prints the name of each skill whose shipped files or
// security baseline differ between base and the working tree. A skill
// that is new since base counts as changed. The security check scans
// only these, so a new measurement under evals/ does not set it off.
func printChanged(root, base string, out io.Writer) error {
	paths, err := filepath.Glob(filepath.Join(root, "skills", "*", "SKILL.md"))
	if err != nil {
		return err
	}
	for _, p := range paths {
		dir := filepath.Dir(p)
		name := filepath.Base(dir)
		now, err := shippedHash(dir, "")
		if err != nil {
			return err
		}
		then, err := shippedHash(dir, base)
		if err != nil || now != then || baselineChanged(root, base, name) {
			fmt.Fprintln(out, name)
		}
	}
	return nil
}

// baselineChanged reports whether the skill's security baseline differs
// from base, committed or not. git diff would miss a new file that is not
// added yet.
func baselineChanged(root, base, name string) bool {
	rel := "skills/" + name + "/evals/security/baseline.yaml"
	now, nowErr := os.ReadFile(filepath.Join(root, rel))
	cmd := exec.Command("git", "show", base+":"+rel)
	cmd.Dir = root
	then, thenErr := cmd.Output()
	if nowErr != nil || thenErr != nil {
		return (nowErr == nil) != (thenErr == nil)
	}
	return !bytes.Equal(now, then)
}

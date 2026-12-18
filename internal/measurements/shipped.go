package measurements

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tovrleaf/openkata/internal/exclude"
)

// ShippedFile is one file a user installs with a skill. Path is
// slash-separated and relative to the skill folder.
type ShippedFile struct {
	Path string
	Data []byte
}

// Shipped returns the files a user installs with the skill in dir: its
// files minus those exclude.FromInstall names, sorted by path. With tag
// set, such as skills/<name>/v1.0.0, it reads them from that tag with git.
// Otherwise it reads the working tree, choosing files as EvalFiles does.
func Shipped(dir, tag string) ([]ShippedFile, error) {
	if tag != "" {
		return shippedAt(dir, tag)
	}
	all, err := EvalFiles(dir)
	if err != nil {
		return nil, err
	}
	var files []ShippedFile
	for _, rel := range all {
		if exclude.FromInstall(rel) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		files = append(files, ShippedFile{Path: rel, Data: data})
	}
	return files, nil
}

// shippedAt reads the shipped files of the skill in dir as they are at tag.
func shippedAt(dir, tag string) ([]ShippedFile, error) {
	// ls-tree run in the skill folder lists paths relative to it.
	paths, err := gitOut(dir, "ls-tree", "-r", "-z", "--name-only", tag, "--", ".")
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("%s has no files at %s", dir, tag)
	}
	sort.Strings(paths)
	var files []ShippedFile
	for _, rel := range paths {
		// EvalFiles leaves out ._* files, so the tag must too.
		if exclude.FromInstall(rel) || strings.HasPrefix(path.Base(rel), "._") {
			continue
		}
		data, err := exec.Command("git", "-C", dir, "show", tag+":./"+rel).Output()
		if err != nil {
			return nil, fmt.Errorf("reading %s at %s: %w", rel, tag, err)
		}
		files = append(files, ShippedFile{Path: rel, Data: data})
	}
	return files, nil
}

// ShippedHash returns one SHA-256 over the files, in their order. Each
// path and content is prefixed with its length, as in EvalContentHash, so
// a renamed file changes the hash too.
func ShippedHash(files []ShippedFile) string {
	sum := sha256.New()
	for _, f := range files {
		fmt.Fprintf(sum, "%d:%s%d:", len(f.Path), f.Path, len(f.Data))
		sum.Write(f.Data)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

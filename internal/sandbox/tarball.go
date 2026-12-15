package sandbox

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

// packFiles writes a tar of guest paths and their contents, with an entry
// for each parent folder. Paths are absolute inside the guest, such as
// /work/notes.md. Files that start with "#!" are executable, so skill
// scripts can run. Packing in Go keeps out the ._* files and extended
// attributes that macOS tar adds.
func packFiles(files map[string][]byte) ([]byte, error) {
	paths := make([]string, 0, len(files))
	for p := range files {
		clean := path.Clean(p)
		if !path.IsAbs(clean) || clean != p {
			return nil, fmt.Errorf("guest path %q must be absolute and clean", p)
		}
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	dirs := map[string]bool{}
	for _, p := range paths {
		if err := writeParents(tw, dirs, path.Dir(p)); err != nil {
			return nil, err
		}
		data := files[p]
		mode := int64(0o644)
		if bytes.HasPrefix(data, []byte("#!")) {
			mode = 0o755
		}
		hdr := &tar.Header{Name: strings.TrimPrefix(p, "/"), Mode: mode, Size: int64(len(data)), Typeflag: tar.TypeReg}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if _, err := tw.Write(data); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeParents writes a folder entry for dir and each of its parents not yet written.
func writeParents(tw *tar.Writer, done map[string]bool, dir string) error {
	if dir == "/" || done[dir] {
		return nil
	}
	if err := writeParents(tw, done, path.Dir(dir)); err != nil {
		return err
	}
	done[dir] = true
	return tw.WriteHeader(&tar.Header{Name: strings.TrimPrefix(dir, "/") + "/", Mode: 0o755, Typeflag: tar.TypeDir})
}

// unpackWorkspace reads a tar of the workspace into a map of relative path
// to contents. It skips folders, links and ._* files, and rejects a path
// that leaves the workspace.
func unpackWorkspace(data []byte) (map[string]string, error) {
	files := map[string]string{}
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reading workspace tar: %w", err)
		}
		name := path.Clean(strings.TrimPrefix(hdr.Name, "./"))
		if path.IsAbs(name) || name == ".." || strings.HasPrefix(name, "../") {
			return nil, fmt.Errorf("workspace tar entry %q leaves the workspace", hdr.Name)
		}
		if hdr.Typeflag != tar.TypeReg || strings.HasPrefix(path.Base(name), "._") {
			continue
		}
		content, err := io.ReadAll(tr)
		if err != nil {
			return nil, fmt.Errorf("reading %s from workspace tar: %w", name, err)
		}
		files[name] = string(content)
	}
}

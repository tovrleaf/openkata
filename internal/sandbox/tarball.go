package sandbox

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// File is one file of a job or a workspace: its contents and mode, or
// the target of a symbolic link.
type File struct {
	Data []byte
	// Mode holds the permission bits. Zero means 0644.
	Mode fs.FileMode
	// Link, when set, makes the file a symbolic link to this target, kept
	// as written. Data and Mode are then ignored.
	Link string
}

// Text returns a file with data. It is executable when it starts with
// "#!", so skill scripts can run.
func Text(data []byte) File {
	if bytes.HasPrefix(data, []byte("#!")) {
		return File{Data: data, Mode: 0o755}
	}
	return File{Data: data, Mode: 0o644}
}

// Contents returns the data of each regular file, leaving out links.
func Contents(files map[string]File) map[string]string {
	out := make(map[string]string, len(files))
	for p, f := range files {
		if f.Link == "" {
			out[p] = string(f.Data)
		}
	}
	return out
}

// packFiles writes a tar of guest paths and their files, with an entry
// for each parent folder. Paths are absolute inside the guest, such as
// /work/notes.md. A link is written as a link and never followed.
// Packing in Go keeps out the ._* files and extended attributes that
// macOS tar adds.
func packFiles(files map[string]File) ([]byte, error) {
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
		f := files[p]
		name := strings.TrimPrefix(p, "/")
		if f.Link != "" {
			if err := tw.WriteHeader(&tar.Header{Name: name, Linkname: f.Link, Mode: 0o777, Typeflag: tar.TypeSymlink}); err != nil {
				return nil, err
			}
			continue
		}
		mode := f.Mode.Perm()
		if mode == 0 {
			mode = 0o644
		}
		hdr := &tar.Header{Name: name, Mode: int64(mode), Size: int64(len(f.Data)), Typeflag: tar.TypeReg}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.Data); err != nil {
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

// unpackWorkspace reads a tar of the workspace into a map of relative
// path to file. It keeps each file's permission bits and each link's
// target, without following it. It skips folders, other entry types and
// ._* files, and rejects a path that leaves the workspace.
func unpackWorkspace(data []byte) (map[string]File, error) {
	files := map[string]File{}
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
		if strings.HasPrefix(path.Base(name), "._") {
			continue
		}
		switch hdr.Typeflag {
		case tar.TypeSymlink:
			files[name] = File{Link: hdr.Linkname}
		case tar.TypeReg:
			content, err := io.ReadAll(tr)
			if err != nil {
				return nil, fmt.Errorf("reading %s from workspace tar: %w", name, err)
			}
			files[name] = File{Data: content, Mode: fs.FileMode(hdr.Mode).Perm()}
		}
	}
}

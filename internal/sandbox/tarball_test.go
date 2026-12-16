package sandbox

import (
	"archive/tar"
	"bytes"
	"io"
	"maps"
	"testing"
)

// tarEntries lists a tar's entries as name -> mode, with contents for files.
func tarEntries(t *testing.T, data []byte) (modes map[string]int64, contents map[string]string) {
	t.Helper()
	modes, contents = map[string]int64{}, map[string]string{}
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return modes, contents
		}
		if err != nil {
			t.Fatal(err)
		}
		modes[hdr.Name] = hdr.Mode
		if hdr.Typeflag == tar.TypeReg {
			b, _ := io.ReadAll(tr)
			contents[hdr.Name] = string(b)
		}
	}
}

func TestPackFiles(t *testing.T) {
	data, err := packFiles(map[string]File{
		"/job/prompt.md":                     Text([]byte("do it")),
		"/work/notes.md":                     Text([]byte("hello")),
		"/home/node/.claude/skills/s/run.sh": Text([]byte("#!/bin/sh\necho hi\n")),
	})
	if err != nil {
		t.Fatal(err)
	}
	modes, contents := tarEntries(t, data)

	wantContents := map[string]string{
		"job/prompt.md":                     "do it",
		"work/notes.md":                     "hello",
		"home/node/.claude/skills/s/run.sh": "#!/bin/sh\necho hi\n",
	}
	if !maps.Equal(contents, wantContents) {
		t.Errorf("packFiles() files = %v, want %v", contents, wantContents)
	}
	for _, dir := range []string{"job/", "work/", "home/", "home/node/", "home/node/.claude/skills/s/"} {
		if _, ok := modes[dir]; !ok {
			t.Errorf("packFiles() has no folder entry %q", dir)
		}
	}
	if modes["home/node/.claude/skills/s/run.sh"] != 0o755 {
		t.Errorf("script mode = %o, want 755", modes["home/node/.claude/skills/s/run.sh"])
	}
	if modes["work/notes.md"] != 0o644 {
		t.Errorf("notes.md mode = %o, want 644", modes["work/notes.md"])
	}
	for name := range modes {
		if bytes.Contains([]byte(name), []byte("._")) {
			t.Errorf("packFiles() wrote %q, want no ._* entries", name)
		}
	}
}

func TestPackFilesRejectsBadPaths(t *testing.T) {
	for _, p := range []string{"work/a", "/work/../etc/passwd", "/work//a"} {
		if _, err := packFiles(map[string]File{p: {}}); err == nil {
			t.Errorf("packFiles(%q) error = nil, want an error", p)
		}
	}
}

// buildTar writes entries as given, for the unpack tests.
func buildTar(t *testing.T, entries []tar.Header, bodies map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, h := range entries {
		h.Size = int64(len(bodies[h.Name]))
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(bodies[h.Name]))
	}
	tw.Close()
	return buf.Bytes()
}

func TestUnpackWorkspace(t *testing.T) {
	data := buildTar(t, []tar.Header{
		{Name: "./", Typeflag: tar.TypeDir},
		{Name: "./notes.md", Typeflag: tar.TypeReg},
		{Name: "./sub/", Typeflag: tar.TypeDir},
		{Name: "./sub/a.txt", Typeflag: tar.TypeReg},
		{Name: "./._notes.md", Typeflag: tar.TypeReg},
		{Name: "./sub/._a.txt", Typeflag: tar.TypeReg},
		{Name: "./link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"},
	}, map[string]string{"./notes.md": "hello", "./sub/a.txt": "a", "./._notes.md": "junk", "./sub/._a.txt": "junk"})

	got, err := unpackWorkspace(data)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"notes.md": "hello", "sub/a.txt": "a"}
	if !maps.Equal(Contents(got), want) {
		t.Errorf("unpackWorkspace() = %v, want %v", Contents(got), want)
	}
	// A link that leaves the workspace comes back as a link, unfollowed.
	if got["link"].Link != "/etc/passwd" || got["link"].Data != nil {
		t.Errorf("link = %+v, want a link to /etc/passwd with no data", got["link"])
	}
}

func TestUnpackWorkspaceRejectsEscape(t *testing.T) {
	for _, name := range []string{"../evil", "/etc/passwd", "./a/../../evil"} {
		data := buildTar(t, []tar.Header{{Name: name, Typeflag: tar.TypeReg}}, nil)
		if _, err := unpackWorkspace(data); err == nil {
			t.Errorf("unpackWorkspace(%q) error = nil, want an error", name)
		}
	}
}

func TestPackUnpackRoundTrip(t *testing.T) {
	in := map[string]File{
		"/w/a.md":      {Data: []byte("x"), Mode: 0o644},
		"/w/b/c.md":    {Data: []byte("y"), Mode: 0o600},
		"/w/run.sh":    {Data: []byte("echo hi\n"), Mode: 0o755},
		"/w/link":      {Link: "b/c.md"},
		"/w/outside":   {Link: "../../etc/passwd"},
		"/w/plain.txt": {Data: []byte("no mode")},
	}
	data, err := packFiles(in)
	if err != nil {
		t.Fatal(err)
	}
	got, err := unpackWorkspace(data)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]File{
		"w/a.md":      {Data: []byte("x"), Mode: 0o644},
		"w/b/c.md":    {Data: []byte("y"), Mode: 0o600},
		"w/run.sh":    {Data: []byte("echo hi\n"), Mode: 0o755},
		"w/link":      {Link: "b/c.md"},
		"w/outside":   {Link: "../../etc/passwd"},
		"w/plain.txt": {Data: []byte("no mode"), Mode: 0o644},
	}
	if len(got) != len(want) {
		t.Fatalf("round trip = %v, want %v", got, want)
	}
	for p, w := range want {
		g := got[p]
		if !bytes.Equal(g.Data, w.Data) || g.Mode != w.Mode || g.Link != w.Link {
			t.Errorf("round trip %s = %+v, want %+v", p, g, w)
		}
	}
}

func TestText(t *testing.T) {
	if got := Text([]byte("#!/bin/sh\n")).Mode; got != 0o755 {
		t.Errorf("Text(script).Mode = %o, want 755", got)
	}
	if got := Text([]byte("hello")).Mode; got != 0o644 {
		t.Errorf("Text(text).Mode = %o, want 644", got)
	}
}

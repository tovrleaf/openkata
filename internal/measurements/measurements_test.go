package measurements

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestForVersion(t *testing.T) {
	files := []File{
		{Name: "2026-01-01T000000.json", Data: []byte(`{"skill_version":"1.0.0","score":90}`)},
		{Name: "2026-02-01T000000.json", Data: []byte(`{"skill_version":"1.0.0","score":97}`)},
		{Name: "2026-03-01T000000.json", Data: []byte(`{"skill_version":"1.1.0","score":99}`)},
		{Name: "2026-04-01T000000.json", Data: []byte(`not json`)},
	}

	tests := []struct {
		name      string
		version   string
		wantScore int
		wantOK    bool
	}{
		{"newest for the version counts", "1.0.0", 97, true},
		{"newer file for another version does not hide it", "1.0.0", 97, true},
		{"the newer version has its own", "1.1.0", 99, true},
		{"no file for the version", "2.0.0", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ForVersion[Quality](files, tt.version)
			if ok != tt.wantOK || got.Score != tt.wantScore {
				t.Errorf("ForVersion(%q) = %d, %v; want %d, %v", tt.version, got.Score, ok, tt.wantScore, tt.wantOK)
			}
		})
	}
}

func TestForVersionSkipsBrokenNewest(t *testing.T) {
	files := []File{
		{Name: "2026-01-01T000000.json", Data: []byte(`{"skill_version":"1.0.0","startup":10}`)},
		{Name: "2026-02-01T000000.json", Data: []byte(`{"skill_version":"1.0.0","startup":"many"}`)},
	}
	got, ok := ForVersion[Tokens](files, "1.0.0")
	if !ok || got.Startup != 10 {
		t.Errorf("got %+v, %v; want startup 10", got, ok)
	}
}

func TestReadDir(t *testing.T) {
	skill := t.TempDir()
	dir := filepath.Join(skill, "evals", QualityDir)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "2026-12-08T101500.json"), []byte(`{"skill_version":"1.0.0","score":97}`), 0o644)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte(`x`), 0o644)

	files := ReadDir(skill, QualityDir)
	if len(files) != 1 || files[0].Name != "2026-12-08T101500.json" {
		t.Fatalf("ReadDir = %+v, want the one .json file", files)
	}
	if q, ok := QualityFor(skill, "1.0.0"); !ok || q.Score != 97 {
		t.Errorf("QualityFor = %+v, %v", q, ok)
	}
	if _, ok := TokensFor(skill, "1.0.0"); ok {
		t.Error("TokensFor found a count in a missing folder")
	}
}

func TestFileName(t *testing.T) {
	at := time.Date(2026, 12, 8, 12, 15, 0, 0, time.FixedZone("EET", 2*3600))
	if got := FileName(at); got != "2026-12-08T101500.json" {
		t.Errorf("FileName = %q", got)
	}
}

func TestHashMatchesShasum(t *testing.T) {
	path, err := exec.LookPath("shasum")
	if err != nil {
		t.Skip("shasum not installed")
	}
	f := filepath.Join(t.TempDir(), "SKILL.md")
	data := []byte("---\nname: x\n---\n\nBody\n")
	os.WriteFile(f, data, 0o644)
	out, err := exec.Command(path, "-a", "256", f).Output()
	if err != nil {
		t.Fatal(err)
	}
	want, _, _ := strings.Cut(string(out), " ")
	if got := Hash(data); got != want {
		t.Errorf("Hash = %s, shasum = %s", got, want)
	}
}

func TestFrontmatterVersion(t *testing.T) {
	tests := []struct {
		name, md, want string
	}{
		{"quoted", "---\nname: x\nmetadata:\n  version: \"1.3.0\"\n  tags: a\n---\n", "1.3.0"},
		{"bare", "---\nmetadata:\n  tags: a\n  version: 2.0.1\n---\n", "2.0.1"},
		{"top-level version is not metadata", "---\nversion: 9.9.9\nmetadata:\n  tags: a\n---\n", ""},
		{"none", "---\nname: x\n---\nmetadata:\n  version: 1.0.0\n", ""},
		{"no frontmatter", "# Title\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FrontmatterVersion([]byte(tt.md)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFrontmatter(t *testing.T) {
	md := "---\nname: demo\ndescription: >\n  Does a thing.\n  Use when asked.\nmetadata:\n  version: \"1.0.0\"\n---\n\n# Demo\n"
	name, desc := Frontmatter([]byte(md))
	if name != "demo" || desc != "Does a thing. Use when asked." {
		t.Errorf("got %q, %q", name, desc)
	}
	name, desc = Frontmatter([]byte("---\nname: a\ndescription: \"One line.\"\n---\n"))
	if name != "a" || desc != "One line." {
		t.Errorf("got %q, %q", name, desc)
	}
}

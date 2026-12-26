package factory

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var escapeCodes = regexp.MustCompile("\x1b\\[[0-9;]*m")

func statusItems() []ItemStatus {
	return []ItemStatus{
		{Branch: "feat/0001-a", Dir: "/w/a", Phase: PhaseFailed, Jobs: 2,
			Time: 3 * time.Second, Stopped: "it broke",
			PR: &PR{Number: 1, State: "CLOSED"}},
		{Branch: "feat/0002-longer-name", Dir: "/w/b", Phase: PhasePROpen,
			Problem: "gh failed",
			PR:      &PR{Number: 22, State: "OPEN"}},
		{Branch: "x", Dir: "/w/c", Phase: PhaseMerged, PR: &PR{Number: 3, State: "MERGED"}},
		{Branch: "y", Dir: "/w/d", Phase: PhaseBuilding},
		{Branch: "z", Dir: "/w/e", Phase: PhaseVerifying},
		{Branch: "v", Dir: "/w/f", Phase: PhaseVerified},
		{Branch: "p", Dir: "/w/g", Phase: PhasePlanning},
		{Branch: "q", Dir: "/w/h", Phase: PhaseApproved},
	}
}

func TestPrintStatusNoColorUnchanged(t *testing.T) {
	var out bytes.Buffer
	PrintStatus(&out, statusItems()[:2], false)
	want := "BRANCH                 PHASE              PULL REQUEST  JOBS  TIME  TOKENS IN/OUT\n" +
		"feat/0001-a            failed             #1 closed     2     3s    0/0\n" +
		"feat/0002-longer-name  pull request open  #22 open      0     0s    -\n" +
		"a stopped: it broke\nb: gh failed\n"
	if out.String() != want {
		t.Errorf("PrintStatus() =\n%q\nwant\n%q", out.String(), want)
	}
}

func TestPrintStatusColors(t *testing.T) {
	var out bytes.Buffer
	PrintStatus(&out, statusItems(), true)
	got := out.String()
	for _, w := range []string{
		"\x1b[1mBRANCH\x1b[0m",
		"\x1b[31mfailed\x1b[0m", "\x1b[33mbuilding\x1b[0m", "\x1b[33mverifying\x1b[0m",
		"\x1b[32mverified\x1b[0m", "\x1b[32mpull request open\x1b[0m", "\x1b[2mmerged\x1b[0m",
		"\x1b[32m#22 open\x1b[0m", "\x1b[35m#3 merged\x1b[0m", "\x1b[31m#1 closed\x1b[0m",
		"\x1b[31ma stopped: it broke\x1b[0m", "\x1b[31mb: gh failed\x1b[0m",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("output lacks %q:\n%q", w, got)
		}
	}
	for _, plain := range []string{"planning", "approved"} {
		if !strings.Contains(got, plain+" ") || strings.Contains(got, "m"+plain) {
			t.Errorf("%s should be plain:\n%q", plain, got)
		}
	}
}

func TestPrintStatusColorAligns(t *testing.T) {
	var colored, plain bytes.Buffer
	PrintStatus(&colored, statusItems(), true)
	PrintStatus(&plain, statusItems(), false)
	c := strings.Split(escapeCodes.ReplaceAllString(colored.String(), ""), "\n")
	p := strings.Split(plain.String(), "\n")
	if len(c) != len(p) {
		t.Fatalf("line counts differ: %d and %d", len(c), len(p))
	}
	for i := range c {
		// tabwriter trims nothing, so the strip of colors equals plain.
		if strings.TrimRight(c[i], " ") != strings.TrimRight(p[i], " ") {
			t.Errorf("line %d differs:\ncolor: %q\nplain: %q", i, c[i], p[i])
		}
	}
}

func TestGHPRForReadsMergedAt(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in *number,state,url,mergedAt*) ;; *) exit 1;; esac\n" +
		"echo '[{\"number\":4,\"state\":\"MERGED\",\"url\":\"u\",\"mergedAt\":\"2026-12-20T10:00:00Z\"}]'\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	pr, err := GH{Dir: t.TempDir()}.PRFor("feature/x")
	if err != nil || pr == nil || pr.MergedAt != "2026-12-20T10:00:00Z" {
		t.Errorf("PRFor() = %+v, %v", pr, err)
	}
}

func TestPrintItemStatusNoColor(t *testing.T) {
	var out bytes.Buffer
	item := statusItems()[1]
	item.Jobs = 3
	item.Time = 5 * time.Second
	item.Tokens.Input = 1500
	item.Tokens.Output = 20
	PrintItemStatus(&out, item, false)
	want := "PHASE              JOBS  TIME  TOKENS IN/OUT\n" +
		"pull request open  3     5s    1.5k/20\n" +
		"b: gh failed\n"
	if out.String() != want {
		t.Errorf("PrintItemStatus() =\n%q\nwant\n%q", out.String(), want)
	}
	if strings.Contains(out.String(), "BRANCH") || strings.Contains(out.String(), "PULL REQUEST") {
		t.Errorf("table keeps a left-out column:\n%q", out.String())
	}
}

func TestPrintItemStatusColor(t *testing.T) {
	var out bytes.Buffer
	item := statusItems()[1]
	PrintItemStatus(&out, item, true)
	got := out.String()
	for _, w := range []string{
		"\x1b[1mPHASE\x1b[0m", "\x1b[1mJOBS\x1b[0m",
		"\x1b[32mpull request open\x1b[0m", "\x1b[31mb: gh failed\x1b[0m",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("output lacks %q:\n%q", w, got)
		}
	}
	// Only the phase is colored in a row: no color moves to JOBS.
	row := strings.Split(got, "\n")[1]
	if strings.Count(row, "\x1b[") != 2 {
		t.Errorf("row has more than the phase's color: %q", row)
	}
	plain := escapeCodes.ReplaceAllString(got, "")
	var nc bytes.Buffer
	PrintItemStatus(&nc, item, false)
	if strings.TrimRight(strings.Split(plain, "\n")[1], " ") != strings.TrimRight(strings.Split(nc.String(), "\n")[1], " ") {
		t.Errorf("colored row does not line up with plain:\n%q\n%q", plain, nc.String())
	}
	// Failed phase is red.
	var f bytes.Buffer
	PrintItemStatus(&f, statusItems()[0], true)
	if !strings.Contains(f.String(), "\x1b[31mfailed\x1b[0m") {
		t.Errorf("failed phase not red: %q", f.String())
	}
}

func TestStatusTitle(t *testing.T) {
	now := time.Date(2026, 12, 26, 15, 4, 5, 0, time.UTC)
	for _, c := range []struct{ branch, want string }{
		{"", "kobo status \u00b7 15:04:05"},
		{"feature/0051-risk-critical-thinking", "kobo status \u00b7 0051-risk-critical-thinking \u00b7 15:04:05"},
		{"feature/a/b", "kobo status \u00b7 a/b \u00b7 15:04:05"},
		{"main", "kobo status \u00b7 main \u00b7 15:04:05"},
	} {
		if got := StatusTitle(c.branch, now); got != c.want {
			t.Errorf("StatusTitle(%q) = %q, want %q", c.branch, got, c.want)
		}
	}
}

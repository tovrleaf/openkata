package factory

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tovrleaf/openkata/internal/ghapp"
)

func appPublisherFixture(t *testing.T, onPR func(map[string]string)) (AppPublisher, string) {
	t.Helper()
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL": "/dev/null", "GIT_CONFIG_SYSTEM": "/dev/null",
		"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t",
	} {
		t.Setenv(k, v)
	}
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	bare := filepath.Join(t.TempDir(), "r.git")
	run(t.TempDir(), "init", "-q", "--bare", bare)
	work := t.TempDir()
	run(work, "init", "-q", "-b", "feat")
	run(work, "commit", "-q", "--allow-empty", "-m", "x")
	run(work, "remote", "add", "origin", bare)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keyFile := filepath.Join(t.TempDir(), "app.pem")
	pemData := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	if err := os.WriteFile(keyFile, pemData, 0o600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/o/n/installation":
			io.WriteString(w, `{"id":7}`)
		case "/app/installations/7/access_tokens":
			io.WriteString(w, `{"token":"ghs_secret"}`)
		case "/repos/o/n/pulls":
			var b map[string]string
			json.NewDecoder(r.Body).Decode(&b)
			onPR(b)
			io.WriteString(w, `{"html_url":"https://github.com/o/n/pull/1"}`)
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	app := &ghapp.App{ID: 42, KeyFile: keyFile, Repo: "o/n", API: srv.URL, PushURL: bare}
	return AppPublisher{GH: GH{Dir: work}, App: app}, work
}

func TestAppPublisherPush(t *testing.T) {
	pub, work := appPublisherFixture(t, func(map[string]string) {})
	if err := pub.Push("feat"); err != nil {
		t.Fatal(err)
	}
	g := Git{work}
	up, err := g.Run("rev-parse", "--abbrev-ref", "feat@{upstream}")
	if err != nil || up != "origin/feat" {
		t.Fatalf("upstream %q %v", up, err)
	}
	local, _ := g.Run("rev-parse", "feat")
	remote, _ := g.Run("rev-parse", "origin/feat")
	if local == "" || local != remote {
		t.Errorf("origin/feat %q, want %q", remote, local)
	}
}

func TestAppPublisherPushLease(t *testing.T) {
	pub, work := appPublisherFixture(t, func(map[string]string) {})
	pub.Lease = true
	g := Git{work}
	// The branch is not on origin: the lease is empty and the push works.
	if err := pub.Push("feat"); err != nil {
		t.Fatal(err)
	}
	// A rebased branch replaces the one on origin.
	if _, err := g.Run("commit", "-q", "--allow-empty", "--amend", "-m", "y"); err != nil {
		t.Fatal(err)
	}
	if err := pub.Push("feat"); err != nil {
		t.Fatalf("rebased branch: %v", err)
	}
	// A branch on origin with no tracking ref gets the right lease.
	if _, err := g.Run("update-ref", "-d", "refs/remotes/origin/feat"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Run("commit", "-q", "--allow-empty", "--amend", "-m", "v"); err != nil {
		t.Fatal(err)
	}
	if err := pub.Push("feat"); err != nil {
		t.Fatalf("no tracking ref: %v", err)
	}
	local, _ := g.Run("rev-parse", "feat")
	if remote, _ := g.Run("rev-parse", "origin/feat"); remote != local {
		t.Errorf("origin/feat %q, want %q", remote, local)
	}
}

func TestAppPublisherPushLeaseRefused(t *testing.T) {
	pub, work := appPublisherFixture(t, func(map[string]string) {})
	pub.Lease = true
	g := Git{work}
	if err := pub.Push("feat"); err != nil {
		t.Fatal(err)
	}
	bare, err := g.Run("remote", "get-url", "origin")
	if err != nil {
		t.Fatal(err)
	}
	// Someone else's commit lands on origin right after kobo reads the
	// lease: a git wrapper plays that part after ls-remote.
	other := t.TempDir()
	if out, err := exec.Command("git", "clone", "-q", "-b", "feat", bare, other).CombinedOutput(); err != nil {
		t.Fatalf("clone: %v: %s", err, out)
	}
	og := Git{other}
	if _, err := og.Run("commit", "-q", "--allow-empty", "-m", "theirs"); err != nil {
		t.Fatal(err)
	}
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	wrap := t.TempDir()
	script := "#!/bin/sh\n" + realGit + ` "$@"
rc=$?
case " $* " in *" ls-remote "*) ` + realGit + " -C " + other + " push -q origin feat;; esac\nexit $rc\n"
	if err := os.WriteFile(filepath.Join(wrap, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", wrap+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := g.Run("commit", "-q", "--allow-empty", "--amend", "-m", "mine"); err != nil {
		t.Fatal(err)
	}
	err = pub.Push("feat")
	if err == nil || !strings.Contains(err.Error(), "changed since kobo read it") {
		t.Fatalf("Push() = %v, want the changed-branch error", err)
	}
}

func TestAppPublisherPushRefusesRewrite(t *testing.T) {
	pub, work := appPublisherFixture(t, func(map[string]string) {})
	g := Git{work}
	if err := pub.Push("feat"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Run("commit", "-q", "--allow-empty", "--amend", "-m", "mine"); err != nil {
		t.Fatal(err)
	}
	if err := pub.Push("feat"); err == nil {
		t.Fatal("a plain push replaced a rewritten branch")
	}
}

func TestAppPublisherCreate(t *testing.T) {
	var got map[string]string
	pub, _ := appPublisherFixture(t, func(b map[string]string) { got = b })
	body := filepath.Join(t.TempDir(), "pr.md")
	if err := os.WriteFile(body, []byte("The body.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	u, err := pub.Create("feat", "A title", body)
	if err != nil || u != "https://github.com/o/n/pull/1" {
		t.Fatalf("%q %v", u, err)
	}
	if got["body"] != "The body.\n" || got["title"] != "A title" || got["head"] != "feat" {
		t.Errorf("sent %v", got)
	}
	if _, err := pub.Create("feat", "A title", body+".missing"); err == nil ||
		!strings.Contains(err.Error(), "missing") {
		t.Errorf("missing body file: %v", err)
	}
}

func TestAppPublisherLeaksNoToken(t *testing.T) {
	pub, work := appPublisherFixture(t, func(map[string]string) {})
	body := filepath.Join(t.TempDir(), "pr.md")
	if err := os.WriteFile(body, []byte("The body.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := pub.Push("feat"); err != nil {
		t.Fatal(err)
	}
	u, err := pub.Create("feat", "A title", body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(u, "ghs_secret") {
		t.Errorf("token in the pull request URL %q", u)
	}
	// A failed push must not carry the token in its error either.
	pub.App.PushURL = filepath.Join(t.TempDir(), "missing.git")
	if err := pub.Push("feat"); err == nil || strings.Contains(err.Error(), "ghs_secret") {
		t.Errorf("push error %v", err)
	}
	// No file in the repository, its .git or the job state holds it.
	err = filepath.WalkDir(work, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr == nil && strings.Contains(string(b), "ghs_secret") {
			t.Errorf("token in %s", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

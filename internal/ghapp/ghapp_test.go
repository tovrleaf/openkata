package ghapp

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tovrleaf/openkata/internal/gittest"
)

func TestMain(m *testing.M) {
	gittest.Isolate()
	os.Exit(m.Run())
}

func writeKey(t *testing.T, pkcs8 bool) (*rsa.PrivateKey, string) {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	blk := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}
	if pkcs8 {
		der, err := x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			t.Fatal(err)
		}
		blk = &pem.Block{Type: "PRIVATE KEY", Bytes: der}
	}
	p := filepath.Join(t.TempDir(), "app.pem")
	if err := os.WriteFile(p, pem.EncodeToMemory(blk), 0o600); err != nil {
		t.Fatal(err)
	}
	return k, p
}

func TestFromSettings(t *testing.T) {
	for _, origin := range []string{
		"git@github.com:o/n.git",
		"https://github.com/o/n",
		"https://github.com/o/n.git",
	} {
		a, err := FromSettings(1, origin)
		if err != nil {
			t.Fatalf("%s: %v", origin, err)
		}
		if a.Repo != "o/n" || a.PushURL != "https://x-access-token@github.com/o/n.git" {
			t.Errorf("%s: got %q %q", origin, a.Repo, a.PushURL)
		}
	}
	for _, origin := range []string{"git@gitlab.com:o/n.git", "https://example.com/o/n", "", "/tmp/x"} {
		if _, err := FromSettings(1, origin); !errors.Is(err, ErrNotSetUp) {
			t.Errorf("%q: want ErrNotSetUp, got %v", origin, err)
		}
	}
}

func TestCheck(t *testing.T) {
	_, good := writeKey(t, false)
	ec, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, _ := x509.MarshalPKCS8PrivateKey(ec)
	ecFile := filepath.Join(t.TempDir(), "ec.pem")
	os.WriteFile(ecFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600)

	cases := []struct {
		name string
		a    App
		want string
	}{
		{"ok", App{ID: 1, KeyFile: good, Repo: "o/n"}, ""},
		{"id", App{KeyFile: good, Repo: "o/n"}, "app_id"},
		{"key file", App{ID: 1, KeyFile: good + "x", Repo: "o/n"}, "no key file"},
		{"not rsa", App{ID: 1, KeyFile: ecFile, Repo: "o/n"}, "not an RSA key"},
		{"origin", App{ID: 1, KeyFile: good}, "origin"},
	}
	for _, c := range cases {
		err := c.a.Check()
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			continue
		}
		if !errors.Is(err, ErrNotSetUp) || !strings.Contains(err.Error(), c.want) ||
			!strings.Contains(err.Error(), "The GitHub App") {
			t.Errorf("%s: got %v", c.name, err)
		}
	}
}

func fakeGitHub(t *testing.T, pub *rsa.PublicKey, installStatus int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verify := func() {
			tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			parts := strings.Split(tok, ".")
			if len(parts) != 3 {
				t.Errorf("bad jwt %q", tok)
				return
			}
			sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
			sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
			if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig); err != nil {
				t.Errorf("signature: %v", err)
			}
			raw, _ := base64.RawURLEncoding.DecodeString(parts[1])
			var c struct{ Iss, Iat, Exp int64 }
			json.Unmarshal(raw, &c)
			now := time.Now().Unix()
			if c.Iss != 42 || c.Iat > now-55 || c.Iat < now-65 || c.Exp < now+530 || c.Exp > now+550 {
				t.Errorf("claims %+v", c)
			}
		}
		switch r.URL.Path {
		case "/repos/o/n/installation":
			verify()
			if installStatus != 200 {
				w.WriteHeader(installStatus)
				io.WriteString(w, `{"message":"Not Found"}`)
				return
			}
			io.WriteString(w, `{"id":7}`)
		case "/app/installations/7/access_tokens":
			verify()
			io.WriteString(w, `{"token":"ghs_secret"}`)
		case "/repos/o/n/pulls":
			var b map[string]string
			json.NewDecoder(r.Body).Decode(&b)
			if r.Header.Get("Authorization") != "Bearer ghs_secret" {
				t.Errorf("auth %q", r.Header.Get("Authorization"))
			}
			if b["base"] != "main" || b["head"] != "feat/x" || b["title"] != "T" || b["body"] != "B" {
				t.Errorf("body %v", b)
			}
			if b["title"] == "T" && b["body"] == "B" && r.Header.Get("X-Fail") == "" {
				io.WriteString(w, `{"html_url":"https://github.com/o/n/pull/1"}`)
			}
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	}))
}

func TestToken(t *testing.T) {
	for _, pkcs8 := range []bool{false, true} {
		k, file := writeKey(t, pkcs8)
		srv := fakeGitHub(t, &k.PublicKey, 200)
		a := &App{ID: 42, KeyFile: file, Repo: "o/n", API: srv.URL}
		tok, err := a.Token(context.Background())
		srv.Close()
		if err != nil || tok != "ghs_secret" {
			t.Fatalf("pkcs8=%v: %q %v", pkcs8, tok, err)
		}
	}
}

func TestTokenNotInstalled(t *testing.T) {
	k, file := writeKey(t, false)
	srv := fakeGitHub(t, &k.PublicKey, 404)
	defer srv.Close()
	a := &App{ID: 42, KeyFile: file, Repo: "o/n", API: srv.URL}
	_, err := a.Token(context.Background())
	if err == nil || !strings.Contains(err.Error(), "not installed on o/n") {
		t.Fatalf("got %v", err)
	}
}

func TestCreatePR(t *testing.T) {
	k, _ := writeKey(t, false)
	srv := fakeGitHub(t, &k.PublicKey, 200)
	defer srv.Close()
	a := &App{Repo: "o/n", API: srv.URL}
	u, err := a.CreatePR(context.Background(), "ghs_secret", "feat/x", "T", "B")
	if err != nil || u != "https://github.com/o/n/pull/1" {
		t.Fatalf("%q %v", u, err)
	}
}

func TestCreatePRError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		io.WriteString(w, `{"message":"Validation Failed","errors":[{"message":"A pull request already exists"}]}`)
	}))
	defer srv.Close()
	a := &App{Repo: "o/n", API: srv.URL}
	_, err := a.CreatePR(context.Background(), "t", "b", "T", "B")
	if err == nil || !strings.Contains(err.Error(), "Validation Failed: A pull request already exists") {
		t.Fatalf("got %v", err)
	}
}

// gitRunner runs the real git, and records every command line and env.
type gitRunner struct {
	dir   string
	calls [][]string
	envs  [][]string
	fail  string // when set, push fails with it
}

func (g *gitRunner) RunIn(env []string, stdin io.Reader, args ...string) (string, error) {
	g.calls = append(g.calls, args)
	g.envs = append(g.envs, env)
	if g.fail != "" && args[0] == "push" {
		return "", errors.New("git push: " + g.fail)
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = g.dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = stdin
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\n"), err
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func TestPush(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	bare := filepath.Join(t.TempDir(), "r.git")
	git(t, t.TempDir(), "init", "-q", "--bare", bare)
	work := t.TempDir()
	git(t, work, "init", "-q", "-b", "feat")
	git(t, work, "commit", "-q", "--allow-empty", "-m", "x")

	a := &App{PushURL: bare}
	g := &gitRunner{dir: work}
	if err := a.Push(g, "ghs_secret", "feat"); err != nil {
		t.Fatal(err)
	}
	out, _ := exec.Command("git", "-C", bare, "rev-parse", "--verify", "refs/heads/feat").Output()
	if len(out) == 0 {
		t.Fatal("branch not pushed")
	}
	var sawToken bool
	for i, c := range g.calls {
		if strings.Contains(strings.Join(c, " "), "ghs_secret") {
			t.Errorf("token on command line: %v", c)
		}
		if c[0] == "push" {
			for _, e := range g.envs[i] {
				if e == "OPENKATA_APP_TOKEN=ghs_secret" {
					sawToken = true
				}
			}
			if c[1] != "--no-follow-tags" || c[2] != "--no-verify" || c[3] != bare || c[4] != "feat" {
				t.Errorf("push args %v", c)
			}
		}
	}
	if !sawToken {
		t.Error("token not in the environment")
	}

	g = &gitRunner{dir: work, fail: "denied for ghs_secret"}
	err := a.Push(g, "ghs_secret", "feat")
	if err == nil || strings.Contains(err.Error(), "ghs_secret") || !strings.Contains(err.Error(), "<token>") {
		t.Fatalf("got %v", err)
	}
}

func TestPushSkipsTags(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(cfg, []byte("[push]\n\tfollowTags = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
	bare := filepath.Join(t.TempDir(), "r.git")
	git(t, t.TempDir(), "init", "-q", "--bare", bare)
	work := t.TempDir()
	git(t, work, "init", "-q", "-b", "feat")
	git(t, work, "commit", "-q", "--allow-empty", "-m", "x")
	git(t, work, "tag", "-a", "-m", "v1", "v1")

	a := &App{PushURL: bare}
	if err := a.Push(&gitRunner{dir: work}, "tok", "feat"); err != nil {
		t.Fatal(err)
	}
	if out, _ := exec.Command("git", "-C", bare, "tag").Output(); len(out) != 0 {
		t.Fatalf("tags pushed: %s", out)
	}
}

func TestCheckRewrite(t *testing.T) {
	const push = "https://x-access-token@github.com/o/n.git"
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	run := func(cfg string) error {
		t.Setenv("GIT_CONFIG_GLOBAL", cfg)
		t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")
		return CheckRewrite(&gitRunner{dir: dir}, push)
	}
	conf := func(body string) string {
		p := filepath.Join(t.TempDir(), "gitconfig")
		os.WriteFile(p, []byte(body), 0o600)
		return p
	}
	if err := run("/dev/null"); err != nil {
		t.Errorf("no rules: %v", err)
	}
	if err := run(conf("[url \"git@github.com:\"]\n\tinsteadOf = https://github.com/\n")); err != nil {
		t.Errorf("user form: %v", err)
	}
	for _, body := range []string{
		"[url \"git@github.com:\"]\n\tinsteadOf = https://x-access-token@github.com/\n",
		"[url \"git@github.com:\"]\n\tpushInsteadOf = https://x-access-token@github.com/o/\n",
	} {
		err := run(conf(body))
		if err == nil || !strings.Contains(err.Error(), "url.git@github.com:.") {
			t.Errorf("want rule named, got %v", err)
		}
	}
}

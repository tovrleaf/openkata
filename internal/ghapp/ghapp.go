// Package ghapp talks to GitHub as the kobo GitHub App: it mints the
// app's installation token, opens pull requests and pushes with it.
// It uses the standard library only.
package ghapp

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ErrNotSetUp is wrapped by every error that says the app is not set up.
var ErrNotSetUp = errors.New("the GitHub App is not set up")

const (
	docsHint = `see "The GitHub App" in web/docs/architecture/kobo.md`
	tokenEnv = "OPENKATA_APP_TOKEN"
	helper   = `!f() { test "$1" = get || exit 0; echo "password=${` + tokenEnv + `}"; }; f`
)

// Runner runs git with extra environment variables and stdin.
// factory.Git meets it.
type Runner interface {
	RunIn(env []string, stdin io.Reader, args ...string) (string, error)
}

// App is a GitHub App installed on one repository.
type App struct {
	ID      int64
	KeyFile string // ~/.config/openkata/github-app.pem
	Repo    string // owner/name, from origin
	API     string // https://api.github.com; a test server in tests
	PushURL string // https://x-access-token@github.com/owner/name.git; a bare repo in tests
	Client  *http.Client
}

var originRe = regexp.MustCompile(`^(?:git@github\.com:|(?:https?|ssh|git)://(?:[^@/]+@)?github\.com[:/])([^/\s]+)/([^/\s]+?)(?:\.git)?/?$`)

// FromSettings builds the app from the app ID setting and the URL of
// origin, in SSH or HTTPS form. An origin not on github.com is refused.
func FromSettings(appID int64, originURL string) (*App, error) {
	a := &App{
		ID:     appID,
		API:    "https://api.github.com",
		Client: &http.Client{Timeout: 30 * time.Second},
	}
	if home, err := os.UserHomeDir(); err == nil {
		a.KeyFile = filepath.Join(home, ".config", "openkata", "github-app.pem")
	}
	m := originRe.FindStringSubmatch(strings.TrimSpace(originURL))
	if m == nil {
		return a, fmt.Errorf("%w: origin %q is not a github.com repository; %s", ErrNotSetUp, originURL, docsHint)
	}
	a.Repo = m[1] + "/" + m[2]
	a.PushURL = "https://x-access-token@github.com/" + a.Repo + ".git"
	return a, nil
}

// NoOrigin is the error for a repository with no origin remote.
func NoOrigin() error {
	return notSetUp("no origin remote")
}

func notSetUp(format string, args ...any) error {
	return fmt.Errorf("%w: %s; %s", ErrNotSetUp, fmt.Sprintf(format, args...), docsHint)
}

// Check says whether the app is set up. It needs no network.
func (a *App) Check() error {
	if a.ID == 0 {
		return notSetUp("no factory.github_app.app_id in openkata.yaml")
	}
	if a.Repo == "" {
		return notSetUp("origin is not a github.com repository")
	}
	if _, err := a.key(); err != nil {
		return err
	}
	return nil
}

func (a *App) key() (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(a.KeyFile)
	if err != nil {
		return nil, notSetUp("no key file at %s", a.KeyFile)
	}
	return parseKey(data, a.KeyFile)
}

func parseKey(data []byte, name string) (*rsa.PrivateKey, error) {
	for {
		var block *pemBlock
		block, data = decodePEM(data)
		if block == nil {
			return nil, notSetUp("%s holds no RSA private key", name)
		}
		if block.kind == "EC PRIVATE KEY" {
			return nil, notSetUp("%s holds a key that is not an RSA key", name)
		}
		if k, err := x509.ParsePKCS1PrivateKey(block.bytes); err == nil {
			return k, nil
		}
		k, err := x509.ParsePKCS8PrivateKey(block.bytes)
		if err != nil {
			continue
		}
		if rk, ok := k.(*rsa.PrivateKey); ok {
			return rk, nil
		}
		return nil, notSetUp("%s holds a key that is not an RSA key", name)
	}
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (a *App) jwt(now time.Time) (string, error) {
	key, err := a.key()
	if err != nil {
		return "", err
	}
	head, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{
		"iss": a.ID,
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
	})
	signing := b64(head) + "." + b64(claims)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signing + "." + b64(sig), nil
}

func (a *App) client() *http.Client {
	if a.Client != nil {
		return a.Client
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// call sends one request and decodes a JSON answer into out.
func (a *App) call(ctx context.Context, method, path, bearer string, body any, out any) (int, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(a.API, "/")+path, rd)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.client().Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return resp.StatusCode, err
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Message string `json:"message"`
			Errors  []struct {
				Message string `json:"message"`
			} `json:"errors"`
		}
		msg := strings.TrimSpace(string(data))
		if json.Unmarshal(data, &e) == nil && e.Message != "" {
			msg = e.Message
			for _, x := range e.Errors {
				if x.Message != "" {
					msg += ": " + x.Message
				}
			}
		}
		return resp.StatusCode, fmt.Errorf("github %s %s: %d: %s", method, path, resp.StatusCode, msg)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return resp.StatusCode, fmt.Errorf("github %s %s: bad answer: %w", method, path, err)
		}
	}
	return resp.StatusCode, nil
}

// Token returns an installation token for the repository.
func (a *App) Token(ctx context.Context) (string, error) {
	if err := a.Check(); err != nil {
		return "", err
	}
	j, err := a.jwt(time.Now())
	if err != nil {
		return "", err
	}
	var inst struct {
		ID int64 `json:"id"`
	}
	code, err := a.call(ctx, http.MethodGet, "/repos/"+a.Repo+"/installation", j, nil, &inst)
	if code == http.StatusNotFound {
		return "", fmt.Errorf("the GitHub App is not installed on %s; %s", a.Repo, docsHint)
	}
	if err != nil {
		return "", err
	}
	var tok struct {
		Token string `json:"token"`
	}
	if _, err := a.call(ctx, http.MethodPost, fmt.Sprintf("/app/installations/%d/access_tokens", inst.ID), j, nil, &tok); err != nil {
		return "", err
	}
	if tok.Token == "" {
		return "", errors.New("github returned no installation token")
	}
	return tok.Token, nil
}

// CreatePR opens a pull request from branch into main and returns its URL.
func (a *App) CreatePR(ctx context.Context, token, branch, title, body string) (string, error) {
	var pr struct {
		URL string `json:"html_url"`
	}
	_, err := a.call(ctx, http.MethodPost, "/repos/"+a.Repo+"/pulls", token, map[string]string{
		"title": title, "body": body, "head": branch, "base": "main",
	}, &pr)
	if err != nil {
		return "", err
	}
	return pr.URL, nil
}

// Push runs git push to PushURL with args. The token reaches git only
// through the environment of that one command, and is removed from any
// error returned. It skips the pre-push hook, so a hook never sees the
// token.
func (a *App) Push(g Runner, token string, args ...string) error {
	if err := CheckRewrite(g, a.PushURL); err != nil {
		return err
	}
	env := []string{
		"GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=credential.helper",
		"GIT_CONFIG_VALUE_0=",
		"GIT_CONFIG_KEY_1=credential.helper",
		"GIT_CONFIG_VALUE_1=" + helper,
		tokenEnv + "=" + token,
	}
	_, err := g.RunIn(env, nil, append([]string{"push", "--no-follow-tags", "--no-verify", a.PushURL}, args...)...)
	if err != nil {
		msg := err.Error()
		if token != "" {
			msg = strings.ReplaceAll(msg, token, "<token>")
		}
		return errors.New(msg)
	}
	return nil
}

// CheckRewrite fails when a url.<base>.insteadOf or pushInsteadOf rule
// would rewrite pushURL, which could push as the user and not the app.
// It matches by plain prefix for both kinds of rule. Git takes the
// longest match, so this is stricter, which is safe. Keep it so.
func CheckRewrite(g Runner, pushURL string) error {
	out, err := g.RunIn(nil, nil, "config", "--get-regexp", `^url\..*\.(push)?insteadof$`)
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 { // 1: no such rule
			return nil
		}
		return err
	}
	for _, line := range strings.Split(out, "\n") {
		key, val, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok || val == "" {
			continue
		}
		if strings.HasPrefix(pushURL, val) {
			return fmt.Errorf("the git config rule %s = %s would rewrite the push URL %s and push as you, not the app; remove the rule or narrow it",
				key, val, pushURL)
		}
	}
	return nil
}

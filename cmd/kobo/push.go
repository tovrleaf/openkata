package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/tovrleaf/openkata/internal/factory"
	"github.com/tovrleaf/openkata/internal/ghapp"
	"github.com/tovrleaf/openkata/internal/sandbox"
	"github.com/tovrleaf/openkata/internal/settings"
)

// appFor builds the GitHub App from the settings and origin of the
// repository at root, and checks that it is set up.
func appFor(root string, s settings.Settings) (*ghapp.App, error) {
	origin, err := factory.Git{Dir: root}.Run("remote", "get-url", "origin")
	if err != nil {
		return nil, fmt.Errorf("%w: no origin remote", ghapp.ErrNotSetUp)
	}
	app, err := ghapp.FromSettings(s.Factory.GitHubApp.AppID, origin)
	if err != nil {
		return nil, err
	}
	return app, app.Check()
}

// loadApp finds the repository root of dir, loads its settings and
// returns the checked app.
func loadApp(dir string, stderr io.Writer) (*ghapp.App, string, error) {
	root, err := factory.Git{Dir: dir}.Run("rev-parse", "--show-toplevel")
	if err != nil {
		return nil, "", err
	}
	s, warnings, err := settings.Load(root, sandbox.Names())
	for _, w := range warnings {
		fmt.Fprintf(stderr, "warning: %s\n", w)
	}
	if err != nil {
		return nil, "", err
	}
	app, err := appFor(root, s)
	return app, root, err
}

// runPush runs kobo push: it pushes the current branch as the app.
func runPush(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("kobo push", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: kobo push\n\n"+
			"Pushes the current branch as the GitHub App. It pushes no tags.\n"+
			"Prints the pull request of the branch, when there is one.")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	app, root, err := loadApp(cwd, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := pushBranch(app, root, stdout); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

// pushBranch pushes the current branch of root as the app and prints
// its pull request.
func pushBranch(app *ghapp.App, root string, stdout io.Writer) error {
	g := factory.Git{Dir: root}
	branch, err := g.Run("branch", "--show-current")
	if err != nil {
		return err
	}
	if branch == "" {
		return errors.New("HEAD is detached: check out a branch to push")
	}
	if branch == "main" {
		return errors.New("kobo does not push main")
	}
	pub := factory.AppPublisher{GH: factory.GH{Dir: root}, App: app}
	if err := pub.Push(branch); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Pushed %s as the app.\n", branch)
	if pr, err := pub.PRFor(branch); err == nil && pr != nil {
		fmt.Fprintf(stdout, "Pull request: %s\n", pr.URL)
	}
	return nil
}

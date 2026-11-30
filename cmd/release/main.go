// Command release prints the site release a commit makes, for the deploy
// workflow:
//
//	version=v0.17.0
//	new=true
//
// The lines can be appended to $GITHUB_OUTPUT as they are. version is
// empty when the commit makes no release. new is false when the commit
// already has its release tag, so it must not be tagged again.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/tovrleaf/openkata/internal/changelog"
)

func main() {
	dir := flag.String("dir", ".", "repository directory")
	commit := flag.String("commit", "HEAD", "commit to release")
	flag.Parse()

	if err := run(*dir, *commit, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(dir, commit string, out io.Writer) error {
	next, err := changelog.NextRelease(dir, commit)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "version=%s\nnew=%t\n", next.Version, next.New)
	return err
}

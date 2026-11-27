package templates

import "github.com/tovrleaf/openkata/internal/siteversion"

// ChangelogPath is where the site shows its changelog.
const ChangelogPath = "/changelog/"

// releaseURL returns the release's section on the changelog page, whose
// anchor is the version, such as /changelog/#v0.17.0. A build without a
// release links to the top of the page, where the unreleased changes are.
func releaseURL(version string) string {
	if version == "" || version == siteversion.Dev {
		return ChangelogPath
	}
	return ChangelogPath + "#" + version
}

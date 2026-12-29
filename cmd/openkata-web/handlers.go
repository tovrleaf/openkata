package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/a-h/templ"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/tovrleaf/openkata/cmd/openkata-web/templates"
	"github.com/tovrleaf/openkata/internal/analytics"
	"github.com/tovrleaf/openkata/internal/exclude"
	"github.com/tovrleaf/openkata/internal/versionindex"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

// artifactRedirects maps old artifact names to their current names.
// Used for permanent redirects after renames.
var artifactRedirects = map[string]map[string]string{
	"skills": {
		"create-pr": "github-create-pr",
	},
}

func handleRedirect(w http.ResponseWriter, r *http.Request, artifactType, name string) bool {
	if redirects, ok := artifactRedirects[artifactType]; ok {
		if newName, ok := redirects[name]; ok {
			http.Redirect(w, r, "/"+artifactType+"/"+newName+"/", http.StatusMovedPermanently)
			return true
		}
	}
	return false
}

var (
	artifactLinks   map[string]string // name -> URL path
	artifactLinksMu sync.Mutex
)

// fileArtifactMap maps known file paths to the artifact that owns them.
var fileArtifactMap = map[string]string{
	"docs/context/GLOSSARY.md": "/skills/grill-with-docs/",
	"docs/context/CODEBASE.md": "/skills/grill-with-docs/",
	"docs/adr/":                "/skills/create-adr/",
	"specs/":                   "/skills/spec-workflow/",
	"spec.md":                  "/skills/spec-workflow/",
	"tasks.md":                 "/skills/spec-workflow/",
	"Makefile":                 "/skills/makefile-conventions/",
	"mk/":                      "/skills/makefile-conventions/",
	"profiles/":                "/profiles/",
	"validation-report.md":     "/profiles/spec-validator/",
}

// tabLinkMap maps file paths to same-page tab anchors.
var tabLinkMap = map[string]string{
	"references/ACKNOWLEDGMENTS.md": "#acknowledgments",
}

// buildArtifactLinks reads the index the pages use: the local file in
// development, the bucket's in Lambda.
func buildArtifactLinks(ctx context.Context) map[string]string {
	links := make(map[string]string)
	idx := loadIndex(ctx)
	if idx == nil {
		return links
	}
	for _, artifactType := range []string{"skills", "rules", "profiles"} {
		for name := range idx.Of(artifactType) {
			links[name] = "/" + artifactType + "/" + name + "/"
		}
	}
	return links
}

// getArtifactLinks caches the links once it has some, so a failed read
// is tried again on the next page.
func getArtifactLinks() map[string]string {
	artifactLinksMu.Lock()
	defer artifactLinksMu.Unlock()
	if len(artifactLinks) == 0 {
		artifactLinks = buildArtifactLinks(context.Background())
	}
	return artifactLinks
}

// gitVersions returns released versions for an artifact by reading git tags.
func gitVersions(artifactType, name string) []string {
	pattern := artifactType + "/" + name + "/v*"
	out, err := exec.Command("git", "tag", "-l", pattern).Output()
	if err != nil {
		return nil
	}
	prefix := artifactType + "/" + name + "/v"
	var versions []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			versions = append(versions, strings.TrimPrefix(line, prefix))
		}
	}
	sortVersionsNewestFirst(versions)
	return versions
}

// sortVersionsNewestFirst orders versions by number, so 1.10.0 comes before
// 1.9.0.
func sortVersionsNewestFirst(versions []string) {
	sort.SliceStable(versions, func(i, j int) bool {
		return versionindex.Compare(versions[i], versions[j]) > 0
	})
}

// bucketVersions returns the versions published for an artifact, newest
// first, from the version folders in the bucket.
func bucketVersions(ctx context.Context, artifactType, name string) []string {
	defer timed(ctx, "s3-versions")()
	prefix := artifactType + "/" + name + "/"
	delimiter := "/"
	var versions []string
	var token *string
	for {
		resp, err := s3Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
			Bucket:            &bucket,
			Prefix:            &prefix,
			Delimiter:         &delimiter,
			ContinuationToken: token,
		})
		if err != nil {
			return nil
		}
		for _, p := range resp.CommonPrefixes {
			v := strings.TrimSuffix(strings.TrimPrefix(*p.Prefix, prefix), "/")
			if v != "" {
				versions = append(versions, v)
			}
		}
		if resp.IsTruncated == nil || !*resp.IsTruncated || resp.NextContinuationToken == nil {
			break
		}
		token = resp.NextContinuationToken
	}
	sortVersionsNewestFirst(versions)
	return versions
}

var (
	handleHome           = fixedPage("/", templates.Home())
	handleCatalog        = fixedPage("/catalog/", templates.Catalog())
	handleGettingStarted = fixedPage("/getting-started/", templates.GettingStarted())
	handleDesignSystem   = fixedPage("/design-system/", templates.DesignSystem())
)

// fixedPage serves page at path and "not found" at any path below it.
func fixedPage(path string, page templ.Component) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		page.Render(r.Context(), w)
	}
}

func handleSkills(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/skills/")

	// /skills/ — listing
	if path == "" {
		skills := loadSkillsList(r.Context())
		templates.Skills(skills).Render(r.Context(), w)
		return
	}

	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")

	if len(parts) >= 1 && handleRedirect(w, r, "skills", parts[0]) {
		return
	}

	// /skills/:name/archive or /skills/:name/archive/:version
	if len(parts) >= 2 && parts[1] == "archive" {
		version := ""
		if len(parts) >= 3 {
			version = parts[2]
		}
		handleArchive(w, r, "skills", parts[0], version)
		return
	}

	// /skills/:name/raw/:filepath... — latest version, redirect
	if len(parts) >= 3 && parts[1] == "raw" {
		name := parts[0]
		skill := loadSkillDetailVersion(r.Context(), name, "")
		if skill == nil {
			http.NotFound(w, r)
			return
		}
		filePath := strings.Join(parts[2:], "/")
		http.Redirect(w, r, "/skills/"+name+"/"+skill.Version+"/raw/"+filePath, http.StatusFound)
		return
	}

	// /skills/:name/:version/raw/:filepath...
	if len(parts) >= 4 && parts[2] == "raw" {
		name := parts[0]
		version := parts[1]
		filePath := strings.Join(parts[3:], "/")
		skill := loadSkillDetailVersion(r.Context(), name, version)
		if skill == nil {
			http.NotFound(w, r)
			return
		}
		content, ok := skill.FileContents[filePath]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(content))
		return
	}

	// /skills/:name/:version — detail page for specific version
	if len(parts) == 2 {
		skill := loadSkillDetailVersion(r.Context(), parts[0], parts[1])
		if skill == nil {
			http.NotFound(w, r)
			return
		}
		setPrevNext(r.Context(), skill)
		templates.SkillDetailPage(*skill).Render(r.Context(), w)
		return
	}

	// /skills/:name — show latest version
	if len(parts) == 1 {
		skill := loadSkillDetailVersion(r.Context(), parts[0], "")
		if skill == nil {
			http.NotFound(w, r)
			return
		}
		setPrevNext(r.Context(), skill)
		templates.SkillDetailPage(*skill).Render(r.Context(), w)
		return
	}

	http.NotFound(w, r)
}

// handleVersionsJSON serves the live index, so the search sees the same
// releases as the pages.
func handleVersionsJSON(w http.ResponseWriter, r *http.Request) {
	data := loadVersionsJSON(r.Context())
	if data == nil {
		http.Error(w, "index unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Write(data)
}

func loadVersionsJSON(ctx context.Context) []byte {
	// In dev mode, try local file first
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		data, err := os.ReadFile("web/static/versions.json")
		if err == nil {
			return data
		}
	}

	// Fall back to S3
	if s3Client == nil {
		return nil
	}
	defer timed(ctx, "s3-index")()
	key := "versions.json"
	resp, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &bucket,
		Key:    &key,
	})
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	return data
}

type indexKey struct{}

// sharedIndex holds the index of one request, so a page that needs it
// more than once reads it once.
type sharedIndex struct {
	once sync.Once
	idx  *versionindex.Index
}

// withSharedIndex lets every loadIndex call in a request share one read.
func withSharedIndex(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), indexKey{}, &sharedIndex{})))
	})
}

// loadIndex returns the parsed versions.json, or nil when it cannot be
// read. Within a request wrapped by withSharedIndex, it reads the file
// once.
func loadIndex(ctx context.Context) *versionindex.Index {
	if s, ok := ctx.Value(indexKey{}).(*sharedIndex); ok {
		s.once.Do(func() { s.idx = readIndex(ctx) })
		return s.idx
	}
	return readIndex(ctx)
}

func readIndex(ctx context.Context) *versionindex.Index {
	data := loadVersionsJSON(ctx)
	if data == nil {
		return nil
	}
	idx, err := versionindex.Parse(data)
	if err != nil {
		return nil
	}
	return idx
}

func loadSkillsList(ctx context.Context) []templates.SkillEntry {
	return loadArtifactList(ctx, "skills")
}

func loadDownloadCounts(ctx context.Context) map[string]int {
	counts := make(map[string]int)
	if dbClient == nil {
		return counts
	}
	defer timed(ctx, "dynamodb-downloads")()
	scanResp, err := dbClient.Scan(ctx, &dynamodb.ScanInput{
		TableName: &table,
	})
	if err != nil {
		return counts
	}
	for _, item := range scanResp.Items {
		artAttr, ok := item["artifact"].(*types.AttributeValueMemberS)
		if !ok {
			continue
		}
		dlAttr, ok := item["downloads"].(*types.AttributeValueMemberN)
		if !ok {
			continue
		}
		n, _ := strconv.Atoi(dlAttr.Value)
		counts[artAttr.Value] = n
	}
	return counts
}

func loadArtifactList(ctx context.Context, artifactType string) []templates.SkillEntry {
	idx := loadIndex(ctx)
	if idx == nil {
		return nil
	}
	artifacts := idx.Of(artifactType)

	counts := loadDownloadCounts(ctx)

	var entries []templates.SkillEntry
	for name, info := range artifacts {
		if info.Version == "0.0.0" {
			continue
		}
		entry := templates.SkillEntry{
			Name:        name,
			Version:     info.Version,
			Description: info.Description,
			Tags:        info.Tags,
			Downloads:   counts[artifactType+"/"+name],
			TesslScore:  info.TesslScore,
			Tokens:      tokenCount(info.Tokens),
			Security:    securityScan(info.Security),
		}
		if artifactType == "skills" && len(info.Models) > 0 {
			entry.HasBenchmarks = true
			entry.Models = benchmarkModels(info.Models, idx.EvalModel)
			entry.Newest = entry.Models[0]
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	return entries
}

func setPrevNext(ctx context.Context, detail *templates.ArtifactDetail) {
	if detail == nil {
		return
	}
	// Only the names are needed, so this skips the download counts that
	// loadArtifactList reads.
	idx := loadIndex(ctx)
	if idx == nil {
		return
	}
	var names []string
	for name, info := range idx.Of(detail.Type) {
		if info.Version != "0.0.0" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for i, name := range names {
		if name == detail.Name {
			if i > 0 {
				detail.Prev = names[i-1]
			}
			if i < len(names)-1 {
				detail.Next = names[i+1]
			}
			return
		}
	}
}

func loadSkillDetailVersion(ctx context.Context, name, version string) *templates.ArtifactDetail {
	// Dev mode: read from local filesystem
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		return loadArtifactDetailLocal("skills", name, version, "SKILL.md")
	}
	return loadArtifactDetailS3(ctx, "skills", name, version, "SKILL.md")
}

func loadArtifactDetailS3(ctx context.Context, artifactType, name, version, docFile string) *templates.ArtifactDetail {
	defer timed(ctx, "s3-detail")()
	if s3Client == nil {
		return nil
	}

	idx := loadIndex(ctx)
	if idx == nil {
		return nil
	}
	info, ok := idx.Of(artifactType)[name]
	if !ok {
		return nil
	}
	if version == "" {
		version = info.Version
		if version == "" {
			return nil
		}
	}

	// List files in the artifact prefix
	prefix := artifactType + "/" + name + "/" + version + "/"
	listResp, err := s3Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: &bucket,
		Prefix: &prefix,
	})
	if err != nil || len(listResp.Contents) == 0 {
		return nil
	}

	detail := &templates.ArtifactDetail{
		Type:         artifactType,
		Name:         name,
		Version:      version,
		Description:  info.Description,
		Tags:         info.Tags,
		Versions:     versionsWith(bucketVersions(ctx, artifactType, name), version),
		FileContents: make(map[string]string),
	}

	// Get download count
	counts := loadDownloadCounts(ctx)
	detail.Downloads = counts[artifactType+"/"+name]

	// Fetch key files and build file list
	for _, obj := range listResp.Contents {
		relPath := strings.TrimPrefix(*obj.Key, prefix)
		if relPath == "" || strings.HasSuffix(relPath, "/") {
			continue
		}

		// Fetch content for special files regardless of exclusion
		var target *string
		switch relPath {
		case docFile:
			target = &detail.Docs
		case "RATIONALE.md":
			target = &detail.Rationale
		case "CHANGELOG.md":
			target = &detail.Changelog
		case "references/ACKNOWLEDGMENTS.md":
			target = &detail.Acknowledgments
		}

		if target != nil {
			getResp, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
				Bucket: &bucket,
				Key:    obj.Key,
			})
			if err == nil {
				data, err := io.ReadAll(getResp.Body)
				getResp.Body.Close()
				if err == nil {
					if relPath == "CHANGELOG.md" {
						*target = renderMarkdown(filterChangelogByVersion(data, version), name)
					} else {
						*target = renderMarkdown(data, name)
					}
					if !exclude.FromInstall(relPath) {
						detail.FileContents[relPath] = string(data)
						if strings.HasSuffix(relPath, ".md") {
							detail.FileContents["__rendered__"+relPath] = renderMarkdownFull(data, name)
						}
					}
				}
			}
		}

		// Only add non-excluded files to the Files tab and FileContents
		if !exclude.FromInstall(relPath) {
			detail.Files = append(detail.Files, relPath)
			if target == nil {
				getResp, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
					Bucket: &bucket,
					Key:    obj.Key,
				})
				if err == nil {
					data, err := io.ReadAll(getResp.Body)
					getResp.Body.Close()
					if err == nil {
						detail.FileContents[relPath] = string(data)
						if strings.HasSuffix(relPath, ".md") {
							detail.FileContents["__rendered__"+relPath] = renderMarkdownFull(data, name)
						}
					}
				}
			}
		}
	}

	if artifactType == "skills" {
		applyIndexScores(detail, info, idx.EvalModel)
	}

	sort.Strings(detail.Files)
	return detail
}

// versionsWith returns the listed versions, newest first, and makes sure the
// shown version is among them, so the version control always has it.
func versionsWith(listed []string, version string) []string {
	for _, v := range listed {
		if v == version {
			return listed
		}
	}
	listed = append(listed, version)
	sortVersionsNewestFirst(listed)
	return listed
}

// applyIndexScores sets the quality score, the published flag, the
// benchmark models, the token count and the security scan from the index
// entry. Only the latest version gets all of them. A page for an older
// version gets only the models the index lists for that version, and none
// when it lists none: a result must never be shown for a version it was
// not run against.
func applyIndexScores(detail *templates.ArtifactDetail, info versionindex.Artifact, evalModel string) {
	if detail.Version != info.Version {
		if older, ok := info.Versions[detail.Version]; ok {
			detail.Models = benchmarkModels(older.Models, evalModel)
		}
		return
	}
	detail.TesslScore = info.TesslScore
	detail.Published = info.Published
	detail.Models = benchmarkModels(info.Models, evalModel)
	detail.Tokens = tokenCount(info.Tokens)
	detail.Security = securityScan(info.Security)
}

// securityScan converts the index's security scan for the templates. None
// stays none.
func securityScan(s *versionindex.Security) *templates.SecurityScan {
	if s == nil {
		return nil
	}
	convert := func(in []versionindex.SecurityFinding) []templates.SecurityFinding {
		var out []templates.SecurityFinding
		for _, f := range in {
			out = append(out, templates.SecurityFinding{
				Rule: f.Rule, Severity: f.Severity, Pattern: f.Pattern, File: f.File,
				Line: f.Line, Explanation: f.Explanation, LLMVerdict: f.LLMVerdict, Reason: f.Reason,
			})
		}
		return out
	}
	return &templates.SecurityScan{
		Band: s.Band, Score: s.Score, Scanner: s.Scanner, ScannerVersion: s.ScannerVersion,
		Findings: convert(s.Findings), LLMOnly: convert(s.LLMOnly), Accepted: convert(s.Accepted),
	}
}

// tokenCount converts the index's token count for the templates. None
// stays none.
func tokenCount(t *versionindex.Tokens) *templates.TokenCount {
	if t == nil {
		return nil
	}
	return &templates.TokenCount{Startup: t.Startup, Activation: t.Activation, Model: t.Model}
}

// benchmarkModels returns the models newest first, by the numbers in
// their IDs, so pages show them in the same order on every load. On
// equal numbers the model named evalModel comes first, then the order
// is by name.
func benchmarkModels(models map[string]versionindex.Model, evalModel string) []templates.BenchmarkModel {
	var out []templates.BenchmarkModel
	order := func(a, b string) int {
		if c := newerModelNumbers(a, b); c != 0 {
			return c
		}
		if a != b && evalModel != "" {
			if a == evalModel {
				return -1
			}
			if b == evalModel {
				return 1
			}
		}
		return strings.Compare(a, b)
	}
	for _, id := range slices.SortedFunc(maps.Keys(models), order) {
		m := models[id]
		bm := templates.BenchmarkModel{ID: id, Label: m.Label, Effectiveness: m.Effectiveness}
		for _, s := range m.Scenarios {
			bm.Scenarios = append(bm.Scenarios, templates.BenchmarkScenario{
				Name: s.Name, Description: s.Description, Pass: s.Pass, Score: s.Score,
			})
		}
		out = append(out, bm)
	}
	return out
}

// newestModelFirst orders model IDs by the numbers in them, highest
// first, so claude-sonnet-5-5 comes before claude-sonnet-4.6. IDs with
// the same numbers are ordered by name.
func newestModelFirst(a, b string) int {
	if c := newerModelNumbers(a, b); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

// newerModelNumbers compares the numbers in two model IDs, highest first.
func newerModelNumbers(a, b string) int {
	return slices.CompareFunc(modelNumbers(b), modelNumbers(a), cmp.Compare[int])
}

// modelNumbers returns the runs of digits in a model ID, in order.
func modelNumbers(id string) []int {
	var nums []int
	for _, f := range strings.FieldsFunc(id, func(r rune) bool { return r < '0' || r > '9' }) {
		n, err := strconv.Atoi(f)
		if err != nil {
			continue
		}
		nums = append(nums, n)
	}
	return nums
}

func loadArtifactDetailLocal(artifactType, name, version, docFile string) *templates.ArtifactDetail {
	dir := artifactType + "/" + name
	mdPath := dir + "/" + docFile
	data, err := os.ReadFile(mdPath)
	if err != nil {
		return nil
	}

	// Get version, description, and tags from versions.json
	var latestVersion, description, tags string
	var bundled *versionindex.Index
	if vjData, err := os.ReadFile("web/static/versions.json"); err == nil {
		if idx, err := versionindex.Parse(vjData); err == nil {
			bundled = idx
			if info, ok := idx.Of(artifactType)[name]; ok {
				latestVersion = info.Version
				description = info.Description
				tags = info.Tags
			}
		}
	}

	allVersions := gitVersions(artifactType, name)

	// If no version specified, use latest
	if version == "" {
		if len(allVersions) > 0 {
			version = allVersions[0]
		} else {
			version = latestVersion
		}
	} else {
		// Validate that the requested version exists
		found := false
		for _, v := range allVersions {
			if v == version {
				found = true
				break
			}
		}
		if !found && version != latestVersion {
			return nil
		}
	}

	detail := &templates.ArtifactDetail{
		Type:         artifactType,
		Name:         name,
		Version:      version,
		Description:  description,
		Tags:         tags,
		Versions:     allVersions,
		Docs:         renderMarkdown(data, name),
		FileContents: make(map[string]string),
	}

	// Changelog
	if cl, err := os.ReadFile(dir + "/CHANGELOG.md"); err == nil {
		detail.Changelog = renderMarkdown(filterChangelogByVersion(cl, version), name)
	}

	// Acknowledgments
	if ack, err := os.ReadFile(dir + "/references/ACKNOWLEDGMENTS.md"); err == nil {
		detail.Acknowledgments = renderMarkdown(ack, name)
	}

	// Rationale
	if rat, err := os.ReadFile(dir + "/RATIONALE.md"); err == nil {
		detail.Rationale = renderMarkdown(rat, name)
	}

	// Walk directory for file list and contents
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		relPath, _ := filepath.Rel(dir, path)
		relPath = filepath.ToSlash(relPath)
		if exclude.FromInstall(relPath) {
			return nil
		}
		detail.Files = append(detail.Files, relPath)
		if content, err := os.ReadFile(path); err == nil {
			detail.FileContents[relPath] = string(content)
			if strings.HasSuffix(relPath, ".md") {
				detail.FileContents["__rendered__"+relPath] = renderMarkdownFull(content, name)
			}
		}
		return nil
	})
	// Load benchmark data for skills
	if artifactType == "skills" && bundled != nil {
		if info, ok := bundled.Skills[name]; ok {
			applyIndexScores(detail, info, bundled.EvalModel)
		}
	}
	sort.Strings(detail.Files)
	return detail
}

// filterChangelogByVersion keeps only changelog sections for versions <= the given version.
// It splits raw markdown by "## " lines and compares version strings.
func filterChangelogByVersion(raw []byte, version string) []byte {
	lines := strings.Split(string(raw), "\n")
	var result []string
	inSection := false
	keep := true

	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			inSection = true
			v := extractVersionFromHeading(line)
			keep = v != "" && v != "Unreleased" && versionindex.Compare(v, version) <= 0
			if keep {
				result = append(result, line)
			}
		} else if inSection && keep {
			result = append(result, line)
		}
	}

	return []byte(strings.Join(result, "\n"))
}

// extractVersionFromHeading extracts a version from a changelog heading like "## [1.2.3] - 2025-05-19".
func extractVersionFromHeading(line string) string {
	// Look for [version] pattern
	start := strings.Index(line, "[")
	end := strings.Index(line, "]")
	if start >= 0 && end > start {
		return line[start+1 : end]
	}
	// Fallback: try bare version after "## "
	parts := strings.Fields(line)
	if len(parts) >= 2 {
		return strings.TrimPrefix(parts[1], "v")
	}
	return ""
}

func stripFrontmatter(src []byte) []byte {
	s := string(src)
	if !strings.HasPrefix(s, "---") {
		return src
	}
	end := strings.Index(s[3:], "\n---")
	if end == -1 {
		return src
	}
	return []byte(strings.TrimLeft(s[end+7:], "\n"))
}

func stripFirstH1(html string) string {
	// Remove the first <h1>...</h1> block from rendered output
	start := strings.Index(html, "<h1")
	if start == -1 {
		return html
	}
	end := strings.Index(html[start:], "</h1>")
	if end == -1 {
		return html
	}
	// Include the closing tag and any trailing newline
	cut := start + end + len("</h1>")
	if cut < len(html) && html[cut] == '\n' {
		cut++
	}
	return html[:start] + html[cut:]
}

// artifactMarkdown renders artifact files. Goldmark is safe for
// concurrent use, so one instance serves every request.
var artifactMarkdown = goldmark.New(
	goldmark.WithExtensions(extension.Table),
	goldmark.WithRendererOptions(html.WithUnsafe()),
)

// renderMarkdown renders like renderMarkdownFull, without the first <h1>.
func renderMarkdown(src []byte, self ...string) string {
	return stripFirstH1(renderMarkdownFull(src, self...))
}

func renderMarkdownFull(src []byte, self ...string) string {
	var buf bytes.Buffer
	if err := artifactMarkdown.Convert(stripFrontmatter(src), &buf); err != nil {
		return ""
	}
	selfName := ""
	if len(self) > 0 {
		selfName = self[0]
	}
	output := addTargetBlankToExternalLinks(buf.String())
	return linkArtifactReferences(output, selfName)
}

func addTargetBlankToExternalLinks(s string) string {
	// Add target="_blank" to links starting with http:// or https://
	result := strings.Builder{}
	for {
		idx := strings.Index(s, "<a ")
		if idx == -1 {
			result.WriteString(s)
			break
		}
		result.WriteString(s[:idx])
		s = s[idx:]
		end := strings.Index(s, ">")
		if end == -1 {
			result.WriteString(s)
			break
		}
		tag := s[:end+1]
		if strings.Contains(tag, "href=\"http://") || strings.Contains(tag, "href=\"https://") {
			// Insert target="_blank" before closing >
			tag = s[:end] + " target=\"_blank\">"
		}
		result.WriteString(tag)
		s = s[end+1:]
	}
	return result.String()
}

// linkArtifactReferences replaces known artifact names and file paths
// with links to their detail pages. Skips content inside <code>, <pre>, and <a> tags.
func linkArtifactReferences(html, self string) string {
	links := getArtifactLinks()
	if len(links) == 0 {
		return html
	}

	// Build sorted list of names (longest first to avoid partial matches)
	names := make([]string, 0, len(links)+len(fileArtifactMap)+len(tabLinkMap))
	for name := range links {
		names = append(names, name)
	}
	for path := range fileArtifactMap {
		names = append(names, path)
	}
	for path := range tabLinkMap {
		names = append(names, path)
	}
	sort.Slice(names, func(i, j int) bool {
		return len(names[i]) > len(names[j])
	})

	// Remove self from names to avoid self-linking
	if self != "" {
		filtered := names[:0]
		for _, n := range names {
			if n != self {
				filtered = append(filtered, n)
			}
		}
		names = filtered
	}

	selfURL := ""
	if self != "" {
		if u, ok := links[self]; ok {
			selfURL = u
		}
	}

	// Process HTML, skipping tags we shouldn't modify
	var result strings.Builder
	for len(html) > 0 {
		// Check if we're at a tag we should skip entirely
		if strings.HasPrefix(html, "<pre") || strings.HasPrefix(html, "<a ") ||
			strings.HasPrefix(html, "<h1") || strings.HasPrefix(html, "<h2") ||
			strings.HasPrefix(html, "<h3") || strings.HasPrefix(html, "<h4") ||
			strings.HasPrefix(html, "<h5") || strings.HasPrefix(html, "<h6") {
			var closeTag string
			switch {
			case strings.HasPrefix(html, "<pre"):
				closeTag = "</pre>"
			case strings.HasPrefix(html, "<a "):
				closeTag = "</a>"
			case strings.HasPrefix(html, "<h1"):
				closeTag = "</h1>"
			case strings.HasPrefix(html, "<h2"):
				closeTag = "</h2>"
			case strings.HasPrefix(html, "<h3"):
				closeTag = "</h3>"
			case strings.HasPrefix(html, "<h4"):
				closeTag = "</h4>"
			case strings.HasPrefix(html, "<h5"):
				closeTag = "</h5>"
			case strings.HasPrefix(html, "<h6"):
				closeTag = "</h6>"
			}
			end := strings.Index(html, closeTag)
			if end == -1 {
				result.WriteString(html)
				break
			}
			end += len(closeTag)
			result.WriteString(html[:end])
			html = html[end:]
			continue
		}
		if strings.HasPrefix(html, "<code") {
			closeTag := "</code>"
			end := strings.Index(html, closeTag)
			if end == -1 {
				result.WriteString(html)
				break
			}
			// Extract content between <code...> and </code>
			tagEnd := strings.Index(html, ">")
			if tagEnd == -1 || tagEnd >= end {
				end += len(closeTag)
				result.WriteString(html[:end])
				html = html[end:]
				continue
			}
			openTag := html[:tagEnd+1]
			content := html[tagEnd+1 : end]
			// Check if content exactly matches an artifact name (skip self)
			if content == self {
				result.WriteString(html[:end+len(closeTag)])
				html = html[end+len(closeTag):]
				continue
			}
			if url, ok := tabLinkMap[content]; ok {
				result.WriteString(`<a href="` + url + `" class="artifact-link">` + openTag + content + closeTag + `</a>`)
				html = html[end+len(closeTag):]
				continue
			}
			if url, ok := links[content]; ok && url != selfURL {
				result.WriteString(`<a href="` + url + `" class="artifact-link">` + openTag + content + closeTag + `</a>`)
			} else if url, ok := fileArtifactMap[content]; ok && url != selfURL {
				result.WriteString(`<a href="` + url + `" class="artifact-link">` + openTag + content + closeTag + `</a>`)
			} else {
				result.WriteString(html[:end+len(closeTag)])
			}
			html = html[end+len(closeTag):]
			continue
		}

		// Check if we're inside any HTML tag (e.g., <p>, <li>)
		if html[0] == '<' {
			end := strings.Index(html, ">")
			if end == -1 {
				result.WriteString(html)
				break
			}
			result.WriteString(html[:end+1])
			html = html[end+1:]
			continue
		}

		// Find the next tag
		nextTag := strings.Index(html, "<")
		if nextTag == -1 {
			nextTag = len(html)
		}
		// Process text segment
		segment := html[:nextTag]
		segment = linkSegment(segment, names, links, selfURL)
		result.WriteString(segment)
		html = html[nextTag:]
	}
	return result.String()
}

func linkSegment(segment string, names []string, links map[string]string, selfURL string) string {
	var replacements []string
	placeholder := "\x00LINK"

	for _, name := range names {
		idx := wordIndex(segment, name)
		if idx == -1 {
			continue
		}

		url, ok := links[name]
		if !ok {
			url, ok = tabLinkMap[name]
		}
		if !ok {
			url = fileArtifactMap[name]
		}
		if url == selfURL {
			continue
		}
		link := `<a href="` + url + `" class="artifact-link">` + name + `</a>`
		replacements = append(replacements, link)
		marker := placeholder + fmt.Sprintf("%d", len(replacements)-1) + "\x00"
		segment = segment[:idx] + marker + segment[idx+len(name):]
	}

	// Restore placeholders
	for i, link := range replacements {
		marker := placeholder + fmt.Sprintf("%d", i) + "\x00"
		segment = strings.Replace(segment, marker, link, 1)
	}
	return segment
}

// wordIndex returns the index of the first use of word in s that is not
// part of a longer word, or -1.
func wordIndex(s, word string) int {
	for from := 0; ; {
		i := strings.Index(s[from:], word)
		if i == -1 {
			return -1
		}
		i += from
		end := i + len(word)
		if (i == 0 || !isWordChar(s[i-1])) && (end == len(s) || !isWordChar(s[end])) {
			return i
		}
		from = i + 1
	}
}

func isWordChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func handleRules(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/rules/")

	// /rules/ — listing
	if path == "" {
		rules := loadRulesList(r.Context())
		templates.Rules(rules).Render(r.Context(), w)
		return
	}

	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")

	if len(parts) >= 1 && handleRedirect(w, r, "rules", parts[0]) {
		return
	}

	// /rules/:name/archive or /rules/:name/archive/:version
	if len(parts) >= 2 && parts[1] == "archive" {
		version := ""
		if len(parts) >= 3 {
			version = parts[2]
		}
		handleArchive(w, r, "rules", parts[0], version)
		return
	}

	// /rules/:name/raw/:filepath... — latest version, redirect
	if len(parts) >= 3 && parts[1] == "raw" {
		name := parts[0]
		rule := loadRuleDetailVersion(r.Context(), name, "")
		if rule == nil {
			http.NotFound(w, r)
			return
		}
		filePath := strings.Join(parts[2:], "/")
		http.Redirect(w, r, "/rules/"+name+"/"+rule.Version+"/raw/"+filePath, http.StatusFound)
		return
	}

	// /rules/:name/:version/raw/:filepath...
	if len(parts) >= 4 && parts[2] == "raw" {
		name := parts[0]
		version := parts[1]
		filePath := strings.Join(parts[3:], "/")
		rule := loadRuleDetailVersion(r.Context(), name, version)
		if rule == nil {
			http.NotFound(w, r)
			return
		}
		content, ok := rule.FileContents[filePath]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(content))
		return
	}

	// /rules/:name/:version — detail for specific version
	if len(parts) == 2 {
		rule := loadRuleDetailVersion(r.Context(), parts[0], parts[1])
		if rule == nil {
			http.NotFound(w, r)
			return
		}
		setPrevNext(r.Context(), rule)
		templates.RuleDetailPage(*rule).Render(r.Context(), w)
		return
	}

	// /rules/:name — show latest version
	if len(parts) == 1 {
		rule := loadRuleDetailVersion(r.Context(), parts[0], "")
		if rule == nil {
			http.NotFound(w, r)
			return
		}
		setPrevNext(r.Context(), rule)
		templates.RuleDetailPage(*rule).Render(r.Context(), w)
		return
	}

	http.NotFound(w, r)
}

func loadRuleDetailVersion(ctx context.Context, name, version string) *templates.ArtifactDetail {
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		return loadArtifactDetailLocal("rules", name, version, "RULE.md")
	}
	return loadArtifactDetailS3(ctx, "rules", name, version, "RULE.md")
}

func loadRulesList(ctx context.Context) []templates.SkillEntry {
	return loadArtifactList(ctx, "rules")
}

func handleArchive(w http.ResponseWriter, r *http.Request, artifactType, name, version string) {
	// Dev mode: serve from local filesystem
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		handleArchiveLocal(w, r, artifactType, name, version)
		return
	}

	if s3Client == nil {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}

	ctx := r.Context()

	// Resolve latest version if not specified
	if version == "" {
		if idx := loadIndex(ctx); idx != nil {
			version = idx.Of(artifactType)[name].Version
		}
		if version == "" {
			http.NotFound(w, r)
			return
		}
	}

	// List all files in the S3 prefix
	prefix := artifactType + "/" + name + "/" + version + "/"
	resp, err := s3Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: &bucket,
		Prefix: &prefix,
	})
	if err != nil || len(resp.Contents) == 0 {
		http.NotFound(w, r)
		return
	}

	// Collect files
	var files []archiveFile

	for _, obj := range resp.Contents {
		key := *obj.Key
		relPath := strings.TrimPrefix(key, prefix)
		if relPath == "" || strings.HasSuffix(relPath, "/") {
			continue
		}
		if exclude.FromInstall(relPath) {
			continue
		}

		getResp, err := s3Client.GetObject(ctx, &s3.GetObjectInput{
			Bucket: &bucket,
			Key:    &key,
		})
		if err != nil {
			continue
		}
		data, err := io.ReadAll(getResp.Body)
		getResp.Body.Close()
		if err != nil {
			continue
		}
		files = append(files, archiveFile{path: relPath, data: data})
	}

	if len(files) == 0 {
		http.NotFound(w, r)
		return
	}

	if err := writeArchive(w, name, version, files); err != nil {
		log.Printf("archive %s/%s %s: %v", artifactType, name, version, err)
		return
	}

	// Increment download counter
	incrementDownload(ctx, artifactType+"/"+name)

	// A nil *dynamodb.Client passes RecordDownload's nil check as an
	// interface, so check it here.
	if dbClient != nil {
		analytics.RecordDownload(ctx, dbClient, analytics.Event{
			Artifact: artifactType + "/" + name,
			Version:  version,
			Source:   "web",
			Client:   analytics.ParseClient(r.Header.Get("User-Agent")),
			Country:  r.Header.Get("CloudFront-Viewer-Country"),
		})
	}
}

func handleArchiveLocal(w http.ResponseWriter, r *http.Request, artifactType, name, version string) {
	dir := artifactType + "/" + name

	if _, err := os.Stat(dir); err != nil {
		http.NotFound(w, r)
		return
	}

	if version == "" {
		idx := loadIndex(r.Context())
		if idx == nil {
			http.NotFound(w, r)
			return
		}
		info, ok := idx.Of(artifactType)[name]
		if !ok || info.Version == "0.0.0" {
			http.NotFound(w, r)
			return
		}
		version = info.Version
	}

	var files []archiveFile

	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		relPath, _ := filepath.Rel(dir, path)
		relPath = filepath.ToSlash(relPath)
		if exclude.FromInstall(relPath) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		files = append(files, archiveFile{path: relPath, data: data})
		return nil
	})

	if len(files) == 0 {
		http.NotFound(w, r)
		return
	}

	if err := writeArchive(w, name, version, files); err != nil {
		log.Printf("archive %s/%s %s: %v", artifactType, name, version, err)
	}
}

type archiveFile struct {
	path string
	data []byte
}

// writeArchive streams name-version.tar.gz holding files under name/,
// plus a .openkata-manifest.json with their checksums.
func writeArchive(w http.ResponseWriter, name, version string, files []archiveFile) error {
	checksums := make(map[string]string)
	for _, f := range files {
		checksums[f.path] = "sha256:" + sha256Sum(f.data)
	}
	checksumJSON, err := json.MarshalIndent(checksums, "    ", "  ")
	if err != nil {
		return err
	}
	manifest := fmt.Sprintf(`{
  "name": %q,
  "version": %q,
  "source": "github.com/tovrleaf/openkata",
  "checksums": %s
}
`, name, version, string(checksumJSON))
	files = append(files, archiveFile{path: ".openkata-manifest.json", data: []byte(manifest)})

	filename := fmt.Sprintf("%s-%s.tar.gz", name, version)
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", "attachment; filename="+filename)

	gw := gzip.NewWriter(w)
	tw := tar.NewWriter(gw)
	for _, f := range files {
		if err := tw.WriteHeader(&tar.Header{
			Name: name + "/" + f.path,
			Size: int64(len(f.data)),
			Mode: 0644,
		}); err != nil {
			return err
		}
		if _, err := tw.Write(f.data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gw.Close()
}

func incrementDownload(ctx context.Context, artifact string) {
	if dbClient == nil {
		return
	}
	expr := "ADD downloads :inc"
	dbClient.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &table,
		Key: map[string]types.AttributeValue{
			"artifact": &types.AttributeValueMemberS{Value: artifact},
		},
		UpdateExpression: &expr,
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":inc": &types.AttributeValueMemberN{Value: "1"},
		},
	})
}

func sha256Sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func handleProfiles(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/profiles/")

	if path == "" {
		profiles := loadProfilesList(r.Context())
		templates.Profiles(profiles).Render(r.Context(), w)
		return
	}

	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")

	if len(parts) >= 1 && handleRedirect(w, r, "profiles", parts[0]) {
		return
	}

	// /profiles/:name/archive or /profiles/:name/archive/:version
	if len(parts) >= 2 && parts[1] == "archive" {
		version := ""
		if len(parts) >= 3 {
			version = parts[2]
		}
		handleArchive(w, r, "profiles", parts[0], version)
		return
	}

	// /profiles/:name/raw — redirect to latest version
	if len(parts) == 2 && parts[1] == "raw" {
		name := parts[0]
		profile := loadProfileDetailVersion(r.Context(), name, "")
		if profile == nil {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/profiles/"+name+"/"+profile.Version+"/raw", http.StatusFound)
		return
	}

	// /profiles/:name/:version/raw — serve raw markdown
	if len(parts) == 3 && parts[2] == "raw" {
		name := parts[0]
		version := parts[1]
		profile := loadProfileDetailVersion(r.Context(), name, version)
		if profile == nil {
			http.NotFound(w, r)
			return
		}
		content, ok := profile.FileContents[name+".md"]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(content))
		return
	}

	// /profiles/:name/:version — detail for specific version
	if len(parts) == 2 {
		profile := loadProfileDetailVersion(r.Context(), parts[0], parts[1])
		if profile == nil {
			http.NotFound(w, r)
			return
		}
		setPrevNext(r.Context(), profile)
		templates.ProfileDetailPage(*profile).Render(r.Context(), w)
		return
	}

	// /profiles/:name — show latest version
	if len(parts) == 1 {
		profile := loadProfileDetailVersion(r.Context(), parts[0], "")
		if profile == nil {
			http.NotFound(w, r)
			return
		}
		setPrevNext(r.Context(), profile)
		templates.ProfileDetailPage(*profile).Render(r.Context(), w)
		return
	}

	http.NotFound(w, r)
}

func loadProfilesList(ctx context.Context) []templates.SkillEntry {
	return loadArtifactList(ctx, "profiles")
}

func loadProfileDetailVersion(ctx context.Context, name, version string) *templates.ArtifactDetail {
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		return loadArtifactDetailLocal("profiles", name, version, name+".md")
	}
	return loadArtifactDetailS3(ctx, "profiles", name, version, name+".md")
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	data := templates.StatsData{}

	eventsData, err := os.ReadFile(".local/stats/download-events.json")
	if err != nil {
		data.Empty = true
		templates.Stats(data).Render(r.Context(), w)
		return
	}

	var events []templates.DownloadEvent
	if err := json.Unmarshal(eventsData, &events); err != nil {
		data.Empty = true
		templates.Stats(data).Render(r.Context(), w)
		return
	}

	data.Events = events
	data.TotalDownloads = len(events)

	artifactCounts := make(map[string]int)
	typeCounts := make(map[string]int)
	clientCounts := make(map[string]int)
	countryCounts := make(map[string]int)
	sourceCounts := make(map[string]int)

	for _, ev := range events {
		artifactCounts[ev.Artifact]++
		parts := strings.SplitN(ev.Artifact, "/", 2)
		if len(parts) > 0 {
			typeCounts[parts[0]]++
		}
		if ev.Client != "" {
			clientCounts[ev.Client]++
		}
		if ev.Country != "" {
			countryCounts[ev.Country]++
		}
		if ev.Source != "" {
			sourceCounts[ev.Source]++
		}
	}

	for name, count := range artifactCounts {
		artType := ""
		parts := strings.SplitN(name, "/", 2)
		if len(parts) > 0 {
			artType = parts[0]
		}
		data.Artifacts = append(data.Artifacts, templates.ArtifactStats{Name: name, Type: artType, Downloads: count})
	}
	sort.Slice(data.Artifacts, func(i, j int) bool { return data.Artifacts[i].Downloads > data.Artifacts[j].Downloads })

	for t, count := range typeCounts {
		data.Types = append(data.Types, templates.TypeStats{Type: t, Downloads: count})
	}
	sort.Slice(data.Types, func(i, j int) bool { return data.Types[i].Downloads > data.Types[j].Downloads })

	for client, count := range clientCounts {
		data.Clients = append(data.Clients, templates.ClientStats{Client: client, Downloads: count})
	}
	sort.Slice(data.Clients, func(i, j int) bool { return data.Clients[i].Downloads > data.Clients[j].Downloads })

	for country, count := range countryCounts {
		data.Countries = append(data.Countries, templates.CountryStats{Country: country, Downloads: count})
	}
	sort.Slice(data.Countries, func(i, j int) bool { return data.Countries[i].Downloads > data.Countries[j].Downloads })

	for source, count := range sourceCounts {
		data.Sources = append(data.Sources, templates.SourceStats{Source: source, Downloads: count})
	}
	sort.Slice(data.Sources, func(i, j int) bool { return data.Sources[i].Downloads > data.Sources[j].Downloads })

	// Page metrics
	if metricsData, err := os.ReadFile(".local/stats/page-metrics.json"); err == nil {
		var metrics []templates.DailyMetric
		if err := json.Unmarshal(metricsData, &metrics); err == nil {
			data.PageMetrics = metrics
			for _, m := range metrics {
				data.PageLoads += m.Invocations
			}
		}
	}

	// Page paths
	if pathsData, err := os.ReadFile(".local/stats/page-paths.json"); err == nil {
		type rawPath struct {
			Date  string `json:"date"`
			Path  string `json:"path"`
			Count int    `json:"count"`
			Bot   bool   `json:"bot"`
		}
		var rawPaths []rawPath
		if err := json.Unmarshal(pathsData, &rawPaths); err == nil {
			pathAgg := make(map[string]int)
			for _, rp := range rawPaths {
				if rp.Bot {
					data.BotPageLoads += rp.Count
				} else {
					data.HumanPageLoads += rp.Count
					pathAgg[rp.Path] += rp.Count
				}
			}
			data.PageLoads = data.HumanPageLoads + data.BotPageLoads
			for path, count := range pathAgg {
				pType := "page"
				if strings.Contains(path, "/archive") {
					pType = "download"
				}
				data.PagePaths = append(data.PagePaths, templates.PathStats{Path: path, Type: pType, Count: count})
			}
			sort.Slice(data.PagePaths, func(i, j int) bool { return data.PagePaths[i].Count > data.PagePaths[j].Count })
		}
	}

	templates.Stats(data).Render(r.Context(), w)
}

func handleStatsDetail(w http.ResponseWriter, r *http.Request) {
	artifact := r.URL.Query().Get("artifact")
	version := r.URL.Query().Get("version")

	if artifact == "" {
		http.Error(w, "missing artifact param", http.StatusBadRequest)
		return
	}

	eventsData, err := os.ReadFile(".local/stats/download-events.json")
	if err != nil {
		http.Error(w, "no data", http.StatusNotFound)
		return
	}

	var events []templates.DownloadEvent
	if err := json.Unmarshal(eventsData, &events); err != nil {
		http.Error(w, "bad data", http.StatusInternalServerError)
		return
	}

	// Filter to artifact
	var filtered []templates.DownloadEvent
	versionsSet := make(map[string]bool)
	for _, ev := range events {
		if ev.Artifact != artifact {
			continue
		}
		versionsSet[ev.Version] = true
		if version == "" || ev.Version == version {
			filtered = append(filtered, ev)
		}
	}

	var versions []string
	for v := range versionsSet {
		versions = append(versions, v)
	}
	sortVersionsNewestFirst(versions)

	clientCounts := make(map[string]int)
	countryCounts := make(map[string]int)
	for _, ev := range filtered {
		if ev.Client != "" {
			clientCounts[ev.Client]++
		}
		if ev.Country != "" {
			countryCounts[ev.Country]++
		}
	}

	var clients []templates.ClientStats
	for c, n := range clientCounts {
		clients = append(clients, templates.ClientStats{Client: c, Downloads: n})
	}
	sort.Slice(clients, func(i, j int) bool { return clients[i].Downloads > clients[j].Downloads })

	var countries []templates.CountryStats
	for c, n := range countryCounts {
		countries = append(countries, templates.CountryStats{Country: c, Downloads: n})
	}
	sort.Slice(countries, func(i, j int) bool { return countries[i].Downloads > countries[j].Downloads })

	detail := templates.StatsDetailData{
		Artifact:  artifact,
		Version:   version,
		Versions:  versions,
		Total:     len(filtered),
		Clients:   clients,
		Countries: countries,
		Events:    filtered,
	}

	templates.StatsDetail(detail).Render(r.Context(), w)
}

package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/tovrleaf/openkata/internal/evalresults"
	"github.com/tovrleaf/openkata/internal/settings"
	"github.com/tovrleaf/openkata/internal/versionindex"
)

var (
	local   = flag.Bool("local", false, "Read from local filesystem instead of S3")
	output  = flag.String("out", "", "Output path (default: /tmp/versions.json, or web/static/versions.json with --local)")
	reports = flag.String("reports", "", "A checkout of main to read measurements from: eval reports, quality scores and token counts")
)

func main() {
	flag.Parse()

	if *local {
		runLocal()
	} else {
		runS3()
	}
}

func runLocal() {
	outPath := *output
	if outPath == "" {
		outPath = "web/static/versions.json"
	}

	versions := versionindex.New()
	if err := setEvalModel(versions, "."); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	// Scan skills
	scanLocal("skills", "SKILL.md", func(name string, info versionindex.Artifact) {
		versions.Skills[name] = info
	})

	// Load eval results for skills
	for name, info := range versions.Skills {
		skillDir := filepath.Join("skills", name)
		models := evalresults.ForVersion(readReportFiles(skillDir), info.Version, shippedHash(skillDir, info.Version))
		if models != nil {
			info.Models = models
		}
		info.Versions = olderVersions(skillDir, info.Version, nil)
		versions.Skills[name] = info
	}

	// Quality scores and token counts, from the working tree
	for name, info := range versions.Skills {
		skillDir := filepath.Join("skills", name)
		addMeasurements(&info, skillDir, isPublic(readFileOrNil(filepath.Join(skillDir, ".tessl-plugin", "plugin.json"))))
		versions.Skills[name] = info
	}

	// Scan rules
	scanLocal("rules", "RULE.md", func(name string, info versionindex.Artifact) {
		versions.Rules[name] = info
	})

	// Scan profiles
	entries, _ := os.ReadDir("profiles")
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		data, err := os.ReadFile(filepath.Join("profiles", name, name+".md"))
		if err != nil {
			continue
		}
		desc, tags := parseFrontmatter(string(data))
		versions.Profiles[name] = versionindex.Artifact{
			Version:     latestTag("profiles/" + name),
			Description: desc,
			Tags:        tags,
		}
	}

	data, _ := versions.Marshal()

	os.MkdirAll(filepath.Dir(outPath), 0755)
	if err := os.WriteFile(outPath, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Wrote %s\n", outPath)
	fmt.Println(string(data))
}

// setEvalModel sets the index's eval model from evals.model in the
// openkata.yaml under root. A file that fails to load is an error.
func setEvalModel(versions *versionindex.Index, root string) error {
	s, _, err := settings.Load(root, nil)
	if err != nil {
		return fmt.Errorf("settings: %w", err)
	}
	versions.EvalModel = s.Evals.Model
	return nil
}

func scanLocal(dir, mdFile string, add func(string, versionindex.Artifact)) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		path := filepath.Join(dir, name, mdFile)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		desc, tags := parseFrontmatter(string(data))
		add(name, versionindex.Artifact{
			Version:     latestTag(dir + "/" + name),
			Description: desc,
			Tags:        tags,
		})
	}
}

// latestTag returns the newest version tagged for an artifact, such as
// 1.0.0 for skills/create-adr/v1.0.0, or 0.0.0 when it has no tag.
func latestTag(prefix string) string {
	out, err := exec.Command("git", "tag", "-l", prefix+"/v*", "--sort=-version:refname").Output()
	newest, _, _ := strings.Cut(string(out), "\n")
	if err != nil || newest == "" {
		return "0.0.0"
	}
	return strings.TrimPrefix(newest[strings.LastIndex(newest, "/")+1:], "v")
}

func runS3() {
	bucket := os.Getenv("OPENKATA_BUCKET")
	if bucket == "" {
		bucket = "openkata-artifacts"
	}

	outPath := *output
	if outPath == "" {
		outPath = "/tmp/versions.json"
	}

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load AWS config: %v\n", err)
		os.Exit(1)
	}

	client := s3.NewFromConfig(cfg)
	// Stop before the upload: a partial index would replace the live one.
	versions, err := buildIndexFromBucket(ctx, client, bucket, *reports)
	if err == nil {
		err = setEvalModel(versions, ".")
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	data, err := versions.Marshal()
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(outPath, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write: %v\n", err)
		os.Exit(1)
	}

	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &bucket,
		Key:         aws.String("versions.json"),
		Body:        bytes.NewReader(data),
		ContentType: aws.String("application/json"),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "upload: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Uploaded versions.json to s3://%s/versions.json\n", bucket)
	fmt.Println(string(data))
}

func parseFrontmatter(content string) (description, tags string) {
	if !strings.HasPrefix(content, "---") {
		return "", ""
	}

	end := strings.Index(content[3:], "---")
	if end < 0 {
		return "", ""
	}
	frontmatter := content[3 : end+3]

	lines := strings.Split(frontmatter, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "description:") {
			val := strings.TrimSpace(strings.TrimPrefix(trimmed, "description:"))
			val = strings.Trim(val, `"'`)
			if val != "" && val != ">" && val != "|" {
				description = val
			} else {
				var parts []string
				for j := i + 1; j < len(lines); j++ {
					l := lines[j]
					if len(l) > 0 && (l[0] == ' ' || l[0] == '\t') {
						parts = append(parts, strings.TrimSpace(l))
					} else {
						break
					}
				}
				description = strings.Join(parts, " ")
			}
		}

		if strings.HasPrefix(trimmed, "tags:") {
			tags = strings.TrimSpace(strings.TrimPrefix(trimmed, "tags:"))
			tags = strings.Trim(tags, `"'`)
		}

		if trimmed == "metadata:" {
			for j := i + 1; j < len(lines); j++ {
				ml := strings.TrimSpace(lines[j])
				if strings.HasPrefix(ml, "tags:") {
					tags = strings.TrimSpace(strings.TrimPrefix(ml, "tags:"))
					tags = strings.Trim(tags, `"'`)
					break
				}
				if len(lines[j]) > 0 && lines[j][0] != ' ' && lines[j][0] != '\t' {
					break
				}
			}
		}
	}
	return
}

// readReportFiles returns every file in the skill's evals/results folder,
// with paths relative to it. A missing folder gives none. Which of them
// count is decided by internal/evalresults.
func readReportFiles(skillDir string) []evalresults.File {
	resultsDir := filepath.Join(skillDir, "evals", "results")
	var files []evalresults.File
	filepath.WalkDir(resultsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(resultsDir, path)
		if err != nil {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		files = append(files, evalresults.File{Path: filepath.ToSlash(rel), Data: data})
		return nil
	})
	return files
}

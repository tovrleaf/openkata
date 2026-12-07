package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/tovrleaf/openkata/internal/evalresults"
	"github.com/tovrleaf/openkata/internal/versionindex"
)

// bucketAPI is the part of the S3 client that building the index uses, so
// tests can supply a fake bucket.
type bucketAPI interface {
	GetObject(ctx context.Context, in *s3.GetObjectInput, opts ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	ListObjectsV2(ctx context.Context, in *s3.ListObjectsV2Input, opts ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
}

// buildIndexFromBucket builds the index from what is published in the
// bucket: for each artifact its newest version folder, with the description
// and tags from its main file and, for a skill, the tessl score and the eval
// results, all read from that version's own files.
//
// When reportsDir is set, it is a checkout of main, and a skill's reports
// are also read from reportsDir/skills/<name>/evals/results. Then a report
// committed after a skill's tag counts too. The rules of evalresults apply
// to both sets together, so the newest report of a model counts, wherever
// it was read from.
//
// A failed listing is an error, since it would leave out whole artifacts.
// Eval reports that cannot be read are left out and reported on stderr.
func buildIndexFromBucket(ctx context.Context, client bucketAPI, bucket, reportsDir string) (*versionindex.Index, error) {
	versions := versionindex.New()

	for _, artifactType := range []string{"skills", "rules", "profiles"} {
		names, err := listPrefixes(ctx, client, bucket, artifactType+"/")
		if err != nil {
			return nil, fmt.Errorf("listing %s: %w", artifactType, err)
		}

		for _, name := range names {
			versionList, err := listPrefixes(ctx, client, bucket, artifactType+"/"+name+"/")
			if err != nil {
				return nil, fmt.Errorf("listing %s/%s: %w", artifactType, name, err)
			}
			if len(versionList) == 0 {
				continue
			}

			slices.SortFunc(versionList, versionindex.Compare)
			latest := versionList[len(versionList)-1]
			versionPrefix := artifactType + "/" + name + "/" + latest + "/"

			mdFile := "SKILL.md"
			if artifactType == "rules" {
				mdFile = "RULE.md"
			} else if artifactType == "profiles" {
				mdFile = name + ".md"
			}

			description, tags := readFrontmatterS3(ctx, client, bucket, versionPrefix+mdFile)
			info := versionindex.Artifact{
				Version:     latest,
				Description: description,
				Tags:        tags,
			}

			switch artifactType {
			case "skills":
				info.TesslScore, info.Published = readTesslScore(ctx, client, bucket, versionPrefix)
				files := readEvalReports(ctx, client, bucket, versionPrefix)
				if reportsDir != "" {
					files = append(files, readReportFiles(filepath.Join(reportsDir, "skills", name))...)
				}
				info.Models = evalresults.ForVersion(files, latest)
				versions.Skills[name] = info
			case "rules":
				versions.Rules[name] = info
			case "profiles":
				versions.Profiles[name] = info
			}
		}
	}
	return versions, nil
}

// readTesslScore returns the score from the version's tessl plugin file and
// whether the skill is published, which it is unless the plugin is private.
// A missing file, or a score of zero, means no score.
func readTesslScore(ctx context.Context, client bucketAPI, bucket, versionPrefix string) (int, bool) {
	data, err := getObject(ctx, client, bucket, versionPrefix+".tessl-plugin/plugin.json")
	if err != nil {
		return 0, false
	}
	var plugin struct {
		Score   int  `json:"score"`
		Private bool `json:"private"`
	}
	if json.Unmarshal(data, &plugin) != nil || plugin.Score <= 0 {
		return 0, false
	}
	return plugin.Score, !plugin.Private
}

// readEvalReports returns the eval reports in the version's own
// evals/results folder. Only the newest report of each model is
// downloaded, since evalresults ignores the others.
//
// A report that cannot be downloaded is skipped. Then an older report of
// that model on main can count. It was still run against the current
// version, so it is a real result, only not the newest one.
func readEvalReports(ctx context.Context, client bucketAPI, bucket, versionPrefix string) []evalresults.File {
	resultsPrefix := versionPrefix + "evals/results/"
	keys, err := listKeys(ctx, client, bucket, resultsPrefix)
	if err != nil {
		fmt.Fprintf(os.Stderr, "listing eval results under %s: %v\n", resultsPrefix, err)
		return nil
	}

	paths := make([]string, 0, len(keys))
	for _, k := range keys {
		paths = append(paths, strings.TrimPrefix(k, resultsPrefix))
	}

	var files []evalresults.File
	for _, rel := range evalresults.Newest(paths) {
		data, err := getObject(ctx, client, bucket, resultsPrefix+rel)
		if err != nil {
			fmt.Fprintf(os.Stderr, "reading eval report %s%s: %v\n", resultsPrefix, rel, err)
			continue
		}
		files = append(files, evalresults.File{Path: rel, Data: data})
	}
	return files
}

// listPrefixes returns the names of the folders directly under prefix.
func listPrefixes(ctx context.Context, client bucketAPI, bucket, prefix string) ([]string, error) {
	resp, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket:    &bucket,
		Prefix:    &prefix,
		Delimiter: aws.String("/"),
	})
	if err != nil {
		return nil, err
	}

	var names []string
	for _, p := range resp.CommonPrefixes {
		name := strings.TrimPrefix(*p.Prefix, prefix)
		name = strings.TrimSuffix(name, "/")
		if name != "" {
			names = append(names, name)
		}
	}
	return names, nil
}

// listKeys returns every key under prefix, following the pages of the
// listing.
func listKeys(ctx context.Context, client bucketAPI, bucket, prefix string) ([]string, error) {
	var keys []string
	var token *string
	for {
		resp, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
			Bucket:            &bucket,
			Prefix:            &prefix,
			ContinuationToken: token,
		})
		if err != nil {
			return nil, err
		}
		for _, o := range resp.Contents {
			keys = append(keys, *o.Key)
		}
		if !aws.ToBool(resp.IsTruncated) || resp.NextContinuationToken == nil {
			return keys, nil
		}
		token = resp.NextContinuationToken
	}
}

func getObject(ctx context.Context, client bucketAPI, bucket, key string) ([]byte, error) {
	resp, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func readFrontmatterS3(ctx context.Context, client bucketAPI, bucket, key string) (description, tags string) {
	data, err := getObject(ctx, client, bucket, key)
	if err != nil {
		return "", ""
	}
	return parseFrontmatter(string(data))
}

package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/tovrleaf/openkata/internal/evalresults"
	"github.com/tovrleaf/openkata/internal/measurements"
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
// and tags from its main file.
//
// The measurements of a skill version, its eval reports, quality score and
// token counts, are read only from mainDir, a checkout of main, under
// skills/<name>/evals. The bucket holds what is installed, and never a
// measurement. Then a measurement committed after a skill's tag counts,
// with no release. Without mainDir there are no measurements.
//
// A failed listing is an error, since it would leave out whole artifacts.
func buildIndexFromBucket(ctx context.Context, client bucketAPI, bucket, mainDir string) (*versionindex.Index, error) {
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
				if mainDir != "" {
					skillDir := filepath.Join(mainDir, "skills", name)
					info.Models = evalresults.ForVersion(readReportFiles(skillDir), latest, shippedHash(skillDir, latest))
					addMeasurements(&info, skillDir, readPublic(ctx, client, bucket, versionPrefix))
				}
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

// shippedHash returns the shipped_sha256 of the security file for a skill
// version, read from the skill folder, or "" when there is none. A report
// counts only when it holds this hash.
func shippedHash(skillDir, version string) string {
	s, ok := measurements.SecurityFor(skillDir, version)
	if !ok {
		return ""
	}
	return s.ShippedSHA256
}

// readPublic reports whether the version's tessl plugin file says the
// skill is on the Tessl registry, which it is unless the plugin is private.
// A missing file means it is not.
func readPublic(ctx context.Context, client bucketAPI, bucket, versionPrefix string) bool {
	data, err := getObject(ctx, client, bucket, versionPrefix+".tessl-plugin/plugin.json")
	if err != nil {
		return false
	}
	return isPublic(data)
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

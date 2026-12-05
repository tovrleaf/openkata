package main

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cwtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	logstypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// inStatsDir runs the test in an empty folder with the stats folder made.
func inStatsDir(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(statsDir, 0o755); err != nil {
		t.Fatal(err)
	}
}

// fakeScan answers Scan one page at a time, keeping the items whose
// timestamp is greater as a string than :since, as DynamoDB does.
type fakeScan struct {
	pages [][]string // timestamps
	errAt int        // page that fails, counted from 1; 0 for none
}

func (f *fakeScan) Scan(ctx context.Context, in *dynamodb.ScanInput, opts ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error) {
	page := 0
	if in.ExclusiveStartKey != nil {
		page = len(in.ExclusiveStartKey["page"].(*types.AttributeValueMemberS).Value)
	}
	if page+1 == f.errAt {
		return nil, errors.New("throttled")
	}
	since := in.ExpressionAttributeValues[":since"].(*types.AttributeValueMemberS).Value
	out := &dynamodb.ScanOutput{}
	for _, ts := range f.pages[page] {
		if ts > since {
			out.Items = append(out.Items, map[string]types.AttributeValue{
				"artifact":  &types.AttributeValueMemberS{Value: "skills/x"},
				"timestamp": &types.AttributeValueMemberS{Value: ts},
			})
		}
	}
	if page+1 < len(f.pages) {
		out.LastEvaluatedKey = map[string]types.AttributeValue{
			"page": &types.AttributeValueMemberS{Value: string(make([]byte, page+1))},
		}
	}
	return out, nil
}

func TestFetchDownloads(t *testing.T) {
	inStatsDir(t)
	cur := cursor{Downloads: "2026-06-10T12:00:00.1Z"}
	fetchDownloads(context.Background(), &fakeScan{pages: [][]string{
		{"2026-06-10T12:00:00.05Z", "2026-06-10T12:00:00.12Z"},
		{"2026-06-10T12:00:00.2Z", "2026-06-10T12:00:00.15Z"},
	}}, &cur)

	var got []string
	for _, ev := range loadJSON[[]downloadEvent](eventsFile) {
		got = append(got, ev.Timestamp)
	}
	want := []string{"2026-06-10T12:00:00.12Z", "2026-06-10T12:00:00.2Z", "2026-06-10T12:00:00.15Z"}
	if !slices.Equal(got, want) {
		t.Errorf("events = %v, want %v", got, want)
	}
	if cur.Downloads != "2026-06-10T12:00:00.2Z" {
		t.Errorf("cursor = %s, want the newest event", cur.Downloads)
	}
}

// A failed page keeps everything as it was, so the next run reads again.
func TestFetchDownloadsScanError(t *testing.T) {
	inStatsDir(t)
	cur := cursor{Downloads: "2026-06-10T00:00:00Z"}
	fetchDownloads(context.Background(), &fakeScan{
		pages: [][]string{{"2026-06-10T01:00:00Z"}, {"2026-06-10T02:00:00Z"}}, errAt: 2,
	}, &cur)
	if _, err := os.Stat(eventsFile); err == nil {
		t.Error("events written from a partial scan")
	}
	if cur.Downloads != "2026-06-10T00:00:00Z" {
		t.Errorf("cursor moved to %s", cur.Downloads)
	}
}

type fakeMetrics struct{ start time.Time }

func (f *fakeMetrics) GetMetricStatistics(ctx context.Context, in *cloudwatch.GetMetricStatisticsInput, opts ...func(*cloudwatch.Options)) (*cloudwatch.GetMetricStatisticsOutput, error) {
	f.start = *in.StartTime
	return &cloudwatch.GetMetricStatisticsOutput{Datapoints: []cwtypes.Datapoint{
		{Timestamp: aws.Time(f.start), Sum: aws.Float64(5)},
	}}, nil
}

// Each daily total covers the whole day, even when the last run was
// earlier the same day.
func TestFetchMetricsWholeDays(t *testing.T) {
	inStatsDir(t)
	f := &fakeMetrics{}
	cur := cursor{Metrics: "2026-06-10T14:30:00Z"}
	fetchMetrics(context.Background(), f, &cur)
	if want := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC); !f.start.Equal(want) {
		t.Errorf("start = %v, want %v", f.start, want)
	}
	if got := loadJSON[[]pageMetric](metricsFile); len(got) != 1 || got[0].Date != "2026-06-10" {
		t.Errorf("metrics = %v, want one for 2026-06-10", got)
	}
}

type fakeLogs struct {
	startErr error
	rows     [][2]string // path and count, from a browser
}

func (f *fakeLogs) StartQuery(ctx context.Context, in *cloudwatchlogs.StartQueryInput, opts ...func(*cloudwatchlogs.Options)) (*cloudwatchlogs.StartQueryOutput, error) {
	if f.startErr != nil {
		return nil, f.startErr
	}
	return &cloudwatchlogs.StartQueryOutput{QueryId: aws.String("q")}, nil
}

func (f *fakeLogs) GetQueryResults(ctx context.Context, in *cloudwatchlogs.GetQueryResultsInput, opts ...func(*cloudwatchlogs.Options)) (*cloudwatchlogs.GetQueryResultsOutput, error) {
	out := &cloudwatchlogs.GetQueryResultsOutput{Status: logstypes.QueryStatusComplete}
	for _, r := range f.rows {
		out.Results = append(out.Results, []logstypes.ResultField{
			{Field: aws.String("path"), Value: aws.String(r[0])},
			{Field: aws.String("ua"), Value: aws.String("Mozilla/5.0")},
			{Field: aws.String("cnt"), Value: aws.String(r[1])},
		})
	}
	return out, nil
}

// Paths from earlier runs are kept, and a path counted again today adds
// to today's count.
func TestFetchPathsMerges(t *testing.T) {
	inStatsDir(t)
	pollEvery = time.Millisecond
	t.Cleanup(func() { pollEvery = time.Second })
	today := time.Now().UTC().Format("2006-01-02")
	writeJSON(pathsFile, []pagePath{{Date: "2026-01-01", Path: "/a", Count: 2}, {Date: today, Path: "/a", Count: 3}})

	cur := cursor{Paths: "2026-06-10T00:00:00Z"}
	fetchPaths(context.Background(), &fakeLogs{rows: [][2]string{{"/a", "4"}, {"/b", "1"}}}, &cur)

	got := map[string]int{}
	for _, p := range loadJSON[[]pagePath](pathsFile) {
		got[p.Date+" "+p.Path] += p.Count
	}
	want := map[string]int{"2026-01-01 /a": 2, today + " /a": 7, today + " /b": 1}
	if len(got) != len(want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("paths[%s] = %d, want %d", k, got[k], n)
		}
	}
}

func TestFetchPathsStartError(t *testing.T) {
	inStatsDir(t)
	writeJSON(pathsFile, []pagePath{{Date: "2026-01-01", Path: "/a", Count: 2}})
	cur := cursor{Paths: "2026-06-10T00:00:00Z"}
	fetchPaths(context.Background(), &fakeLogs{startErr: errors.New("denied")}, &cur)
	if got := loadJSON[[]pagePath](pathsFile); len(got) != 1 {
		t.Errorf("paths = %v, want the earlier file kept", got)
	}
	if cur.Paths != "2026-06-10T00:00:00Z" {
		t.Errorf("cursor moved to %s", cur.Paths)
	}
}

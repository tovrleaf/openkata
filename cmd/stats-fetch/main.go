package main

import (
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	cloudwatchtypes "github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	logstypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/tovrleaf/openkata/internal/analytics"
)

const (
	statsDir    = ".local/stats"
	cursorFile  = ".local/stats/cursor.json"
	eventsFile  = ".local/stats/download-events.json"
	metricsFile = ".local/stats/page-metrics.json"
	pathsFile   = ".local/stats/page-paths.json"
	lambdaFunc  = "openkata-web"
	logGroup    = "/aws/lambda/openkata-web"
)

type cursor struct {
	Downloads string `json:"downloads"`
	Metrics   string `json:"metrics"`
	Paths     string `json:"paths"`
}

type downloadEvent struct {
	Artifact  string `json:"artifact"`
	Version   string `json:"version"`
	Source    string `json:"source"`
	Client    string `json:"client"`
	Country   string `json:"country"`
	Timestamp string `json:"timestamp"`
}

type pageMetric struct {
	Date        string `json:"date"`
	Invocations int    `json:"invocations"`
}

type pagePath struct {
	Date  string `json:"date"`
	Path  string `json:"path"`
	Count int    `json:"count"`
	Bot   bool   `json:"bot"`
}

func main() {
	since := flag.String("since", "", "Start date YYYY-MM-DD (default: 30 days ago)")
	flag.Parse()

	if err := os.MkdirAll(statsDir, 0o755); err != nil {
		log.Fatalf("create stats dir: %v", err)
	}

	defaultSince := time.Now().AddDate(0, 0, -30).UTC().Format(time.RFC3339)
	if *since != "" {
		t, err := time.Parse("2006-01-02", *since)
		if err != nil {
			log.Fatalf("invalid --since: %v", err)
		}
		defaultSince = t.UTC().Format(time.RFC3339)
	}

	cur := loadCursor(defaultSince)

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-north-1"))
	if err != nil {
		log.Fatalf("load AWS config: %v", err)
	}

	fetchDownloads(ctx, dynamodb.NewFromConfig(cfg), &cur)
	fetchMetrics(ctx, cloudwatch.NewFromConfig(cfg), &cur)
	fetchPaths(ctx, cloudwatchlogs.NewFromConfig(cfg), &cur)
	saveCursor(cur)

	fmt.Println("stats-fetch complete")
}

func loadCursor(defaultSince string) cursor {
	data, err := os.ReadFile(cursorFile)
	if err != nil {
		return cursor{
			Downloads: defaultSince,
			Metrics:   defaultSince,
			Paths:     defaultSince,
		}
	}
	var c cursor
	if err := json.Unmarshal(data, &c); err != nil {
		return cursor{Downloads: defaultSince, Metrics: defaultSince, Paths: defaultSince}
	}
	return c
}

func saveCursor(c cursor) {
	data, _ := json.MarshalIndent(c, "", "  ")
	if err := os.WriteFile(cursorFile, data, 0o644); err != nil {
		log.Printf("write cursor: %v", err)
	}
}

// The AWS calls each fetch makes, so tests can answer them.
type (
	scanAPI interface {
		Scan(ctx context.Context, in *dynamodb.ScanInput, opts ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error)
	}
	metricsAPI interface {
		GetMetricStatistics(ctx context.Context, in *cloudwatch.GetMetricStatisticsInput, opts ...func(*cloudwatch.Options)) (*cloudwatch.GetMetricStatisticsOutput, error)
	}
	logsAPI interface {
		queryResultsAPI
		StartQuery(ctx context.Context, in *cloudwatchlogs.StartQueryInput, opts ...func(*cloudwatchlogs.Options)) (*cloudwatchlogs.StartQueryOutput, error)
	}
)

func fetchDownloads(ctx context.Context, client scanAPI, cur *cursor) {
	after, err := time.Parse(time.RFC3339Nano, cur.Downloads)
	if err != nil {
		log.Printf("parse downloads cursor: %v", err)
		return
	}
	// DynamoDB compares the timestamps as text, and text with fractions
	// of a second does not sort by time: ".12Z" comes before ".1Z". Ask
	// from the second before the cursor, which sorts below every later
	// time, and keep only the events newer than the cursor.
	since := after.Truncate(time.Second).Add(-time.Second).Format(time.RFC3339)
	table := analytics.TableName
	filterExpr := "#ts > :since"
	input := &dynamodb.ScanInput{
		TableName:        &table,
		FilterExpression: &filterExpr,
		ExpressionAttributeNames: map[string]string{
			"#ts": "timestamp",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":since": &types.AttributeValueMemberS{Value: since},
		},
	}

	var newEvents []downloadEvent
	newest, lastTS := after, cur.Downloads

	for {
		resp, err := client.Scan(ctx, input)
		if err != nil {
			// Save nothing and keep the cursor, so the next run reads
			// the whole window again.
			log.Printf("scan downloads: %v", err)
			return
		}
		for _, item := range resp.Items {
			ev := downloadEvent{
				Artifact:  attrStr(item, "artifact"),
				Version:   attrStr(item, "version"),
				Source:    attrStr(item, "source"),
				Client:    attrStr(item, "client"),
				Country:   attrStr(item, "country"),
				Timestamp: attrStr(item, "timestamp"),
			}
			ts, err := time.Parse(time.RFC3339Nano, ev.Timestamp)
			if err != nil || !ts.After(after) {
				continue
			}
			newEvents = append(newEvents, ev)
			if ts.After(newest) {
				newest, lastTS = ts, ev.Timestamp
			}
		}
		if resp.LastEvaluatedKey == nil {
			break
		}
		input.ExclusiveStartKey = resp.LastEvaluatedKey
	}

	if len(newEvents) > 0 {
		existing := loadJSON[[]downloadEvent](eventsFile)
		existing = append(existing, newEvents...)
		writeJSON(eventsFile, existing)
		cur.Downloads = lastTS
		log.Printf("downloads: %d new events", len(newEvents))
	} else {
		log.Println("downloads: no new events")
	}
}

func fetchMetrics(ctx context.Context, client metricsAPI, cur *cursor) {

	start, err := time.Parse(time.RFC3339, cur.Metrics)
	if err != nil {
		log.Printf("parse metrics cursor: %v", err)
		return
	}
	// Start at midnight, so each daily sum covers the whole day and a
	// second run on the same day does not replace it with a part.
	start = start.UTC().Truncate(24 * time.Hour)
	end := time.Now().UTC()

	resp, err := client.GetMetricStatistics(ctx, &cloudwatch.GetMetricStatisticsInput{
		Namespace:  aws.String("AWS/Lambda"),
		MetricName: aws.String("Invocations"),
		Dimensions: []cloudwatchtypes.Dimension{
			{Name: aws.String("FunctionName"), Value: aws.String(lambdaFunc)},
		},
		StartTime:  &start,
		EndTime:    &end,
		Period:     aws.Int32(86400),
		Statistics: []cloudwatchtypes.Statistic{cloudwatchtypes.StatisticSum},
	})
	if err != nil {
		log.Printf("fetch metrics: %v", err)
		return
	}

	// Build map of new datapoints
	newData := make(map[string]int)
	for _, dp := range resp.Datapoints {
		date := dp.Timestamp.Format("2006-01-02")
		newData[date] = int(*dp.Sum)
	}

	// Merge with existing
	existing := loadJSON[[]pageMetric](metricsFile)
	byDate := make(map[string]int)
	for _, m := range existing {
		byDate[m.Date] = m.Invocations
	}
	for date, count := range newData {
		byDate[date] = count
	}

	var merged []pageMetric
	for date, count := range byDate {
		merged = append(merged, pageMetric{Date: date, Invocations: count})
	}
	slices.SortFunc(merged, func(a, b pageMetric) int { return cmp.Compare(a.Date, b.Date) })
	writeJSON(metricsFile, merged)
	cur.Metrics = end.Format(time.RFC3339)
	log.Printf("metrics: %d datapoints", len(resp.Datapoints))
}

func fetchPaths(ctx context.Context, client logsAPI, cur *cursor) {

	start, err := time.Parse(time.RFC3339, cur.Paths)
	if err != nil {
		log.Printf("parse paths cursor: %v", err)
		return
	}
	end := time.Now().UTC()

	query := `filter @message like /"req":"page"/
| parse @message /"path":"(?<path>[^"]+)"/
| parse @message /"ua":"(?<ua>[^"]+)"/
| stats count() as cnt by path, ua
| sort cnt desc
| limit 500`

	startEpoch := start.Unix()
	endEpoch := end.Unix()
	lg := logGroup

	startResp, err := client.StartQuery(ctx, &cloudwatchlogs.StartQueryInput{
		LogGroupName: &lg,
		StartTime:    &startEpoch,
		EndTime:      &endEpoch,
		QueryString:  &query,
	})
	if err != nil {
		log.Printf("start logs query: %v", err)
		return
	}

	// Poll for results
	// Without results, write nothing and keep the cursor, so the next run
	// asks for this window again.
	waitCtx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	resp, err := waitForQuery(waitCtx, client, startResp.QueryId, pollEvery)
	if err != nil {
		log.Printf("logs query: %v", err)
		return
	}
	// Add today's counts to those of earlier runs. Each run asks only for
	// the time since the last one, so nothing is counted twice.
	type pathKey struct {
		date, path string
		bot        bool
	}
	counts := make(map[pathKey]int)
	for _, p := range loadJSON[[]pagePath](pathsFile) {
		counts[pathKey{p.Date, p.Path, p.Bot}] += p.Count
	}
	today := time.Now().UTC().Format("2006-01-02")
	for _, row := range resp.Results {
		var path, ua string
		var count int
		for _, field := range row {
			if field.Field != nil && field.Value != nil {
				switch *field.Field {
				case "path":
					path = *field.Value
				case "ua":
					ua = *field.Value
				case "cnt":
					fmt.Sscanf(*field.Value, "%d", &count)
				}
			}
		}
		if path != "" {
			counts[pathKey{today, path, isBot(ua)}] += count
		}
	}

	results := make([]pagePath, 0, len(counts))
	for k, count := range counts {
		results = append(results, pagePath{Date: k.date, Path: k.path, Count: count, Bot: k.bot})
	}
	slices.SortFunc(results, func(a, b pagePath) int {
		return cmp.Or(cmp.Compare(a.Date, b.Date), cmp.Compare(a.Path, b.Path))
	})

	writeJSON(pathsFile, results)
	cur.Paths = end.Format(time.RFC3339)
	log.Printf("paths: %d rows for today", len(resp.Results))
}

// queryTimeout bounds the wait for a Logs Insights query.
const queryTimeout = 5 * time.Minute

// pollEvery is how often a Logs Insights query is asked for its results.
var pollEvery = time.Second

type queryResultsAPI interface {
	GetQueryResults(ctx context.Context, in *cloudwatchlogs.GetQueryResultsInput, opts ...func(*cloudwatchlogs.Options)) (*cloudwatchlogs.GetQueryResultsOutput, error)
}

// waitForQuery polls a Logs Insights query every interval until it is
// complete. Any status other than Scheduled or Running is an error, and so
// is the end of ctx.
func waitForQuery(ctx context.Context, client queryResultsAPI, id *string, every time.Duration) (*cloudwatchlogs.GetQueryResultsOutput, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(every):
		}
		resp, err := client.GetQueryResults(ctx, &cloudwatchlogs.GetQueryResultsInput{QueryId: id})
		if err != nil {
			return nil, err
		}
		switch resp.Status {
		case logstypes.QueryStatusComplete:
			return resp, nil
		case logstypes.QueryStatusScheduled, logstypes.QueryStatusRunning:
		default:
			return nil, fmt.Errorf("status %s", resp.Status)
		}
	}
}

func isBot(ua string) bool {
	ua = strings.ToLower(ua)
	for _, pattern := range []string{
		"bot", "spider", "crawl", "slurp", "mediapartners",
		"lighthouse", "pagespeed", "pingdom", "uptimerobot",
		"headlesschrome", "phantomjs", "python-requests",
		"go-http-client", "wget", "curl",
	} {
		if strings.Contains(ua, pattern) {
			return true
		}
	}
	return false
}

func attrStr(item map[string]types.AttributeValue, key string) string {
	if v, ok := item[key].(*types.AttributeValueMemberS); ok {
		return v.Value
	}
	return ""
}

func loadJSON[T any](path string) T {
	var zero T
	data, err := os.ReadFile(path)
	if err != nil {
		return zero
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return zero
	}
	return v
}

func writeJSON(path string, v any) {
	data, _ := json.MarshalIndent(v, "", "  ")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Printf("write %s: %v", path, err)
	}
}

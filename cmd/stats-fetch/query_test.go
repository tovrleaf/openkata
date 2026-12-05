package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
)

// scriptedQuery answers GetQueryResults with one status per call, and
// repeats the last one.
type scriptedQuery struct {
	statuses []types.QueryStatus
	err      error
	calls    int
}

func (s *scriptedQuery) GetQueryResults(ctx context.Context, in *cloudwatchlogs.GetQueryResultsInput, opts ...func(*cloudwatchlogs.Options)) (*cloudwatchlogs.GetQueryResultsOutput, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	st := s.statuses[min(s.calls, len(s.statuses))-1]
	out := &cloudwatchlogs.GetQueryResultsOutput{Status: st}
	if st == types.QueryStatusComplete {
		out.Results = [][]types.ResultField{{{Field: aws.String("path"), Value: aws.String("/x")}}}
	}
	return out, nil
}

func TestWaitForQuery(t *testing.T) {
	tests := []struct {
		name     string
		q        *scriptedQuery
		timeout  time.Duration
		wantErr  bool
		wantCall int
	}{
		{"completes after running", &scriptedQuery{statuses: []types.QueryStatus{"Scheduled", "Running", "Complete"}}, time.Second, false, 3},
		{"timed out", &scriptedQuery{statuses: []types.QueryStatus{"Timeout"}}, time.Second, true, 1},
		{"api error", &scriptedQuery{err: errors.New("throttled")}, time.Second, true, 1},
		{"never finishes", &scriptedQuery{statuses: []types.QueryStatus{"Running"}}, 50 * time.Millisecond, true, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), tt.timeout)
			defer cancel()
			resp, err := waitForQuery(ctx, tt.q, aws.String("id"), time.Millisecond)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && len(resp.Results) != 1 {
				t.Errorf("results = %v, want the completed rows", resp.Results)
			}
			if tt.wantCall >= 0 && tt.q.calls != tt.wantCall {
				t.Errorf("calls = %d, want %d", tt.q.calls, tt.wantCall)
			}
		})
	}
}

package templates

import "testing"

func TestModelLabelFromID(t *testing.T) {
	if got := ModelLabel(BenchmarkModel{ID: "claude-sonnet-5-6"}); got != "Sonnet 5.6" {
		t.Errorf("no label: got %q, want Sonnet 5.6", got)
	}
	if got := ModelLabel(BenchmarkModel{ID: "claude-sonnet-5-6", Label: "Custom"}); got != "Custom" {
		t.Errorf("label: got %q, want Custom", got)
	}
}

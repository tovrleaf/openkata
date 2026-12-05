package changelog

import "testing"

func TestStandIn(t *testing.T) {
	tests := []struct {
		c    commit
		want string
	}{
		{commit{subject: "feat(web): add a page"}, "Add a page"},
		{commit{subject: "fix: élan in titles"}, "Élan in titles"},
		{commit{subject: "Merge pull request #1", merge: true, body: "\n  äö fix\nmore"}, "Äö fix"},
		{commit{subject: "docs: 🚀 launch"}, "🚀 launch"},
		{commit{subject: "chore: "}, ""},
	}
	for _, tt := range tests {
		if got := standIn(tt.c); got != tt.want {
			t.Errorf("standIn(%+v) = %q, want %q", tt.c, got, tt.want)
		}
	}
}

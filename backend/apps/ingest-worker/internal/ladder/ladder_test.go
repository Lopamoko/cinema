package ladder_test

import (
	"reflect"
	"testing"

	"github.com/cinema/ingest-worker/internal/ladder"
)

func labels(in []ladder.Rendition) []string {
	out := make([]string, 0, len(in))
	for _, r := range in {
		out = append(out, r.Label)
	}
	return out
}

func TestCompute_NoUpscaleLadders(t *testing.T) {
	cases := []struct {
		source int
		want   []string
	}{
		{2160, []string{"360p", "720p", "1080p", "2160p"}},
		{1080, []string{"360p", "720p", "1080p"}},
		{720, []string{"360p", "720p"}},
		{540, []string{"360p"}},
		{360, []string{"360p"}},
	}
	for _, c := range cases {
		got := labels(ladder.Compute(c.source))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Compute(%d) = %v, want %v", c.source, got, c.want)
		}
	}
}

func TestCompute_SourceBelow360Clamps(t *testing.T) {
	got := ladder.Compute(240)
	if len(got) != 1 {
		t.Fatalf("expected 1 rendition, got %d", len(got))
	}
	if got[0].Height != 240 {
		t.Errorf("expected clamped height 240, got %d", got[0].Height)
	}
	if got[0].Label != "source" {
		t.Errorf("expected label 'source', got %q", got[0].Label)
	}
}

func TestCompute_ZeroOrNegativeReturnsNothing(t *testing.T) {
	if r := ladder.Compute(0); r != nil {
		t.Errorf("expected nil for 0, got %v", r)
	}
	if r := ladder.Compute(-1); r != nil {
		t.Errorf("expected nil for -1, got %v", r)
	}
}

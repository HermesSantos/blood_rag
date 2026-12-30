package service

import (
	"testing"

	"rag-blood/backend/internal/model"
)

func TestApplyRanksReordersHits(t *testing.T) {
	hits := []model.Hit{
		{ID: 1, SourcePath: "a.md", Score: 0.9},
		{ID: 2, SourcePath: "b.md", Score: 0.8},
		{ID: 3, SourcePath: "c.md", Score: 0.7},
	}
	got := applyRanks(hits, []model.Rank{
		{Index: 2, Score: 0.95},
		{Index: 0, Score: 0.4},
	})
	if len(got) != 2 || got[0].ID != 3 || got[1].ID != 1 {
		t.Fatalf("got %#v", got)
	}
	if got[0].Score != 0.95 {
		t.Fatalf("score %v", got[0].Score)
	}
}

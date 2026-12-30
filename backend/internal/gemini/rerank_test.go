package gemini

import "testing"

func TestParseRanks(t *testing.T) {
	ranks, err := parseRanks("```json\n[{\"index\":2,\"score\":0.9},{\"index\":0,\"score\":0.4},{\"index\":2,\"score\":0.1}]\n```", 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranks) != 2 || ranks[0].Index != 2 || ranks[1].Index != 0 {
		t.Fatalf("got %#v", ranks)
	}
}

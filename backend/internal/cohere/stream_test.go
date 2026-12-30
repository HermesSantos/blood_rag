package cohere

import (
	"strings"
	"testing"
)

func TestReadStreamEmitsContentDelta(t *testing.T) {
	raw := strings.Join([]string{
		`data: {"type":"message-start","delta":{"message":{"role":"assistant","content":[]}}}`,
		`data: {"type":"content-start","delta":{"message":{"content":{"type":"thinking","thinking":""}}}}`,
		`data: {"type":"content-delta","delta":{"message":{"content":{"thinking":"hmm"}}}}`,
		`data: {"type":"content-end"}`,
		`data: {"type":"content-start","delta":{"message":{"content":{"type":"text","text":""}}}}`,
		`data: {"type":"content-delta","delta":{"message":{"content":{"text":"Olá"}}}}`,
		`data: {"type":"content-delta","delta":{"message":{"content":{"text":" mundo"}}}}`,
		`data: {"type":"message-end"}`,
	}, "\n")

	var got strings.Builder
	if err := readStream(strings.NewReader(raw), func(text string) error {
		got.WriteString(text)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got.String() != "Olá mundo" {
		t.Fatalf("got %q", got.String())
	}
}

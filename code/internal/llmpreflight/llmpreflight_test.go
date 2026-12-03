package llmpreflight

import (
	"bytes"
	"testing"
)

func TestEncodeASCIIJSONMatchesContractPingBody(t *testing.T) {
	ping := chatCompletionRequest{
		Model:     "m-code",
		MaxTokens: 8,
		Messages:  []chatMessage{{Role: "user", Content: "Réponds: ok"}},
	}
	got, err := encodeASCIIJSON(ping)
	if err != nil {
		t.Fatalf("encodeASCIIJSON: %v", err)
	}
	want := []byte(`{"model": "m-code", "max_tokens": 8, "messages": [{"role": "user", "content": "R\u00e9ponds: ok"}]}`)
	if !bytes.Equal(got, want) {
		t.Fatalf("body mismatch:\n got: %s\nwant: %s", got, want)
	}
}

package main

import "testing"

func TestAnalyzeCounts(t *testing.T) {
	data := []byte(`Alpha beta beta.

Gamma alpha beta!`)
	m := Analyze("prompt.txt", data)
	if m.Bytes != len(data) {
		t.Fatalf("bytes = %d, want %d", m.Bytes, len(data))
	}
	if m.Words != 6 {
		t.Fatalf("words = %d, want 6", m.Words)
	}
	if m.Lines != 2 {
		t.Fatalf("lines = %d, want 2", m.Lines)
	}
	if m.UniqueWords != 3 {
		t.Fatalf("unique words = %d, want 3", m.UniqueWords)
	}
	if m.TopToken != "beta" || m.TopCount != 3 {
		t.Fatalf("top token = %s(%d), want beta(3)", m.TopToken, m.TopCount)
	}
	if m.Repetition < 0.49 || m.Repetition > 0.51 {
		t.Fatalf("repetition = %f, want about 0.5", m.Repetition)
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	m := Analyze("empty.txt", nil)
	if m.Words != 0 || m.Lines != 0 || m.Repetition != 0 {
		t.Fatalf("unexpected metrics: %+v", m)
	}
	if m.TopToken != "" {
		t.Fatalf("top token = %q, want empty", m.TopToken)
	}
}

func TestTokenizeSplitsPunctuation(t *testing.T) {
	tokens := tokenize("Hello, HELLO! it's fine.")
	want := []string{"hello", "hello", "it", "s", "fine"}
	if len(tokens) != len(want) {
		t.Fatalf("tokens = %v, want %v", tokens, want)
	}
	for i := range want {
		if tokens[i] != want[i] {
			t.Fatalf("tokens = %v, want %v", tokens, want)
		}
	}
}

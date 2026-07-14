package main

import (
	"sort"
	"strings"
	"unicode"
)

type TokenCount struct {
	Token string
	Count int
}

type PromptMetrics struct {
	Path        string
	Bytes       int
	Words       int
	Lines       int
	UniqueWords int
	Repetition  float64
	TopToken    string
	TopCount    int
}

func Analyze(path string, data []byte) PromptMetrics {
	tokens := tokenize(string(data))
	counts := make(map[string]int, len(tokens))
	for _, token := range tokens {
		counts[token]++
	}
	m := PromptMetrics{
		Path:        path,
		Bytes:       len(data),
		Words:       len(tokens),
		Lines:       countLines(data),
		UniqueWords: len(counts),
	}
	if m.Words > 0 {
		m.Repetition = 1 - float64(m.UniqueWords)/float64(m.Words)
	}
	ranked := rankTokens(counts)
	if len(ranked) > 0 {
		m.TopToken = ranked[0].Token
		m.TopCount = ranked[0].Count
	}
	return m
}

func tokenize(text string) []string {
	var tokens []string
	var current strings.Builder
	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current.WriteRune(unicode.ToLower(r))
			continue
		}
		flush()
	}
	flush()
	return tokens
}

func countLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	lines := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) != "" {
			lines++
		}
	}
	return lines
}

func rankTokens(counts map[string]int) []TokenCount {
	ranked := make([]TokenCount, 0, len(counts))
	for token, count := range counts {
		ranked = append(ranked, TokenCount{Token: token, Count: count})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Count == ranked[j].Count {
			return ranked[i].Token < ranked[j].Token
		}
		return ranked[i].Count > ranked[j].Count
	})
	return ranked
}

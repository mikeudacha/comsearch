package words

import (
	"testing"
)

func TestNorm_BasicPhrase(t *testing.T) {
	result := Norm("The quick brown fox jumps over the lazy dog")
	if len(result) == 0 {
		t.Fatal("expected non-empty result")
	}
	// "the" is a stop word, should be filtered
	for _, w := range result {
		if w == "the" {
			t.Errorf("stop word %q should be filtered", w)
		}
	}
}

func TestNorm_EmptyString(t *testing.T) {
	result := Norm("")
	if len(result) != 0 {
		t.Errorf("expected empty result, got %v", result)
	}
}

func TestNorm_StopWordsOnly(t *testing.T) {
	result := Norm("the and or but is are")
	if len(result) != 0 {
		t.Errorf("expected empty result for stop-words-only input, got %v", result)
	}
}

func TestNorm_SingleCharTokensFiltered(t *testing.T) {
	result := Norm("I a x")
	if len(result) != 0 {
		t.Errorf("expected empty result for single-char tokens, got %v", result)
	}
}

func TestNorm_Deduplication(t *testing.T) {
	result := Norm("running running running")
	if len(result) != 1 {
		t.Errorf("expected 1 unique stem, got %d: %v", len(result), result)
	}
}

func TestNorm_Punctuation(t *testing.T) {
	result := Norm("hello, world! testing... 123")
	found := make(map[string]bool)
	for _, w := range result {
		found[w] = true
	}
	if !found["hello"] {
		t.Error("expected 'hello' in result")
	}
	if !found["world"] {
		t.Error("expected 'world' in result")
	}
	if !found["test"] && !found["testing"] {
		t.Error("expected stem of 'testing' in result")
	}
	if !found["123"] {
		t.Error("expected '123' in result")
	}
}

func TestNorm_CaseInsensitive(t *testing.T) {
	lower := Norm("computer")
	upper := Norm("COMPUTER")
	if len(lower) != len(upper) {
		t.Errorf("case sensitivity issue: %v vs %v", lower, upper)
	}
	if len(lower) > 0 && len(upper) > 0 && lower[0] != upper[0] {
		t.Errorf("case sensitivity issue: %q != %q", lower[0], upper[0])
	}
}

func TestNorm_Stemming(t *testing.T) {
	result1 := Norm("running")
	result2 := Norm("runs")
	if len(result1) == 0 || len(result2) == 0 {
		t.Fatal("expected non-empty results")
	}
	if result1[0] != result2[0] {
		t.Errorf("expected same stem for 'running' and 'runs': %q vs %q", result1[0], result2[0])
	}
}

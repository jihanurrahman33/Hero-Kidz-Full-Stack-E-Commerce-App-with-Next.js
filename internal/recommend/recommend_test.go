package recommend

import (
	"slices"
	"testing"
)

var catalog = []Product{
	{"1", "wooden alphabet puzzle for learning letters", "Educational Toy", "3-5"},
	{"2", "alphabet learning flash cards with letters", "Flash Cards", "3-5"},
	{"3", "superhero cape costume", "Costume", "8-10"},
	{"4", "wooden number puzzle", "Educational Toy", "3-5"},
}

func TestRankOrdersBySimilarity(t *testing.T) {
	matches, found := Rank(catalog, "1", 3)
	if !found || len(matches) != 3 {
		t.Fatalf("found=%v matches=%v", found, matches)
	}
	if last := catalog[matches[2].Index].ID; last != "3" {
		t.Errorf("costume should rank last, got %s", last)
	}
	if matches[0].Score < matches[1].Score {
		t.Error("scores not descending")
	}
}

func TestRankUnknownTargetAndLimits(t *testing.T) {
	if _, found := Rank(catalog, "missing", 4); found {
		t.Error("unknown target reported as found")
	}
	if m, _ := Rank(catalog, "1", 99); len(m) != 3 {
		t.Errorf("want 3, got %d", len(m))
	}
	if m, _ := Rank(catalog[:1], "1", 4); len(m) != 0 {
		t.Errorf("want none, got %d", len(m))
	}
}

func TestTokenize(t *testing.T) {
	got := tokenize("The Kid's STEM-kit, is FUN! an ox")
	if want := []string{"kids", "stem-kit", "fun"}; !slices.Equal(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestAgeFactor(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"3-5", "5-8 years", ageOverlapBoost},
		{"3-5", "6-8", ageMismatchPenalty},
		{"4", "3-5", ageOverlapBoost},
		{"", "3-5", ageMismatchPenalty},
		{"all", "3-5", ageMismatchPenalty},
	}
	for _, c := range cases {
		if got := ageFactor(c.a, c.b); got != c.want {
			t.Errorf("ageFactor(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestCategoryFactor(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"STEM Toy", "STEM Toy", sameCategoryBoost},
		{"STEM Toy", "Logic Game", relatedBoost},
		{"STEM Toy", "Costume", costumePenalty},
		{"STEM Toy", "Doll", neutral},
		{"", "Costume", neutral},
	}
	for _, c := range cases {
		if got := categoryFactor(c.a, c.b); got != c.want {
			t.Errorf("categoryFactor(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}

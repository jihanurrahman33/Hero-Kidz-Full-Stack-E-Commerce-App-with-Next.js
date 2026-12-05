// Package recommend ranks products by TF-IDF text similarity, weighted by age
// range and category rules.
package recommend

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	minTokenLength     = 3
	ageOverlapBoost    = 1.15
	ageMismatchPenalty = 0.85
	sameCategoryBoost  = 1.25
	relatedBoost       = 1.15
	costumePenalty     = 0.60
	neutral            = 1.0
)

// Product holds the fields that influence ranking.
type Product struct {
	ID       string
	Text     string
	Category string
	AgeRange string
}

// Match is a ranked candidate; Index points into the slice given to Rank.
type Match struct {
	Index int
	Score float64
}

var stopWords = toSet(strings.Fields(`a about above after again against all am an and any are as at be because been
before being below between both but by cannot could did do does doing down during each few for from further had has
have having he her here hers herself him himself his how i if in into is it its itself me more most my myself no nor
not of off on once only or other ought our ours ourselves out over own same she should so some such than that the
their theirs them themselves then there these they this those through to too under until up very was we were what
when where which while who whom why with would you your yours yourself yourselves`))

var learningCategories = toSet([]string{"Educational Toy", "STEM Toy", "Logic Game", "Flash Cards", "Creative Learning"})

var leadingInt = regexp.MustCompile(`^[+-]?\d+`)

func toSet(words []string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, w := range words {
		set[w] = true
	}
	return set
}

func tokenize(text string) []string {
	cleaned := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			return r
		case unicode.IsSpace(r):
			return ' '
		}
		return -1
	}, strings.ToLower(text))

	var tokens []string
	for _, w := range strings.Fields(cleaned) {
		if len(w) >= minTokenLength && !stopWords[w] {
			tokens = append(tokens, w)
		}
	}
	return tokens
}

type term struct {
	word   string
	weight float64
}

// vectorize returns one L2-normalised TF-IDF vector per document, sorted by word
// so that floating point sums are deterministic.
func vectorize(products []Product) [][]term {
	counts := make([]map[string]int, len(products))
	docFreq := map[string]int{}
	for i, p := range products {
		counts[i] = map[string]int{}
		for _, t := range tokenize(p.Text) {
			counts[i][t]++
		}
		for t := range counts[i] {
			docFreq[t]++
		}
	}

	total := float64(len(products))
	vectors := make([][]term, len(products))
	for i, tf := range counts {
		words := make([]string, 0, len(tf))
		for w := range tf {
			words = append(words, w)
		}
		slices.Sort(words)

		vec := make([]term, len(words))
		var sum float64
		for j, w := range words {
			weight := float64(tf[w]) * (math.Log((1+total)/(1+float64(docFreq[w]))) + 1)
			vec[j] = term{w, weight}
			sum += weight * weight
		}
		for j := range vec {
			vec[j].weight /= math.Sqrt(sum)
		}
		vectors[i] = vec
	}
	return vectors
}

func cosine(a, b []term) float64 {
	var dot float64
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch c := strings.Compare(a[i].word, b[j].word); {
		case c < 0:
			i++
		case c > 0:
			j++
		default:
			dot += a[i].weight * b[j].weight
			i++
			j++
		}
	}
	return dot
}

func parseLeadingInt(s string) (int, bool) {
	n, err := strconv.Atoi(leadingInt.FindString(strings.TrimSpace(s)))
	return n, err == nil
}

// ageBounds parses "3-5". A missing or zero upper bound equals the lower bound.
func ageBounds(r string) (low, high int, ok bool) {
	parts := strings.Split(r, "-")
	low, ok = parseLeadingInt(parts[0])
	high = low
	if len(parts) > 1 {
		if n, valid := parseLeadingInt(parts[1]); valid && n != 0 {
			high = n
		}
	}
	return low, high, ok
}

func ageFactor(a, b string) float64 {
	aLow, aHigh, aOK := ageBounds(a)
	bLow, bHigh, bOK := ageBounds(b)
	if aOK && bOK && max(aLow, bLow) <= min(aHigh, bHigh) {
		return ageOverlapBoost
	}
	return ageMismatchPenalty
}

func categoryFactor(viewed, candidate string) float64 {
	switch {
	case viewed == "" || candidate == "":
		return neutral
	case viewed == candidate:
		return sameCategoryBoost
	case learningCategories[viewed] && learningCategories[candidate]:
		return relatedBoost
	case candidate == "Costume":
		return costumePenalty
	}
	return neutral
}

// Rank returns up to limit products most similar to the one with targetID.
// The boolean is false when targetID is not in products.
func Rank(products []Product, targetID string, limit int) ([]Match, bool) {
	target := slices.IndexFunc(products, func(p Product) bool { return p.ID == targetID })
	if target < 0 {
		return nil, false
	}
	vectors := vectorize(products)
	viewed := products[target]

	matches := make([]Match, 0, len(products)-1)
	for i, p := range products {
		if i == target {
			continue
		}
		score := cosine(vectors[target], vectors[i]) *
			ageFactor(viewed.AgeRange, p.AgeRange) *
			categoryFactor(viewed.Category, p.Category)
		matches = append(matches, Match{i, score})
	}
	slices.SortStableFunc(matches, func(a, b Match) int { return cmp.Compare(b.Score, a.Score) })
	return matches[:min(max(limit, 0), len(matches))], true
}

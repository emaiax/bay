package cli

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// suggest gives the names of commands close to input, quoted: the words near by Jaro-Winkler, then those a few
// typos away, else the one nearest misspelling.
func suggest(input string, dictionary []string) []string {
	in := normalizeWord(input)
	threshold := 0.77
	if len([]rune(in)) > 3 {
		threshold = 0.834
	}
	var words []string
	for _, w := range dictionary {
		if jaroWinkler(normalizeWord(w), in) >= threshold && w != input {
			words = append(words, w)
		}
	}
	slices.SortStableFunc(words, func(a, b string) int {
		da, db := jaroWinkler(a, in), jaroWinkler(b, in)
		switch {
		case da > db:
			return -1
		case da < db:
			return 1
		}
		return 0
	})
	typos := int(math.Ceil(float64(len([]rune(in))) * 0.25))
	var found []string
	for _, w := range words {
		if levenshtein(normalizeWord(w), in) <= typos {
			found = append(found, w)
		}
	}
	if len(found) == 0 {
		for _, w := range words {
			n := normalizeWord(w)
			if levenshtein(n, in) < min(len([]rune(in)), len([]rune(n))) {
				found = []string{w}
				break
			}
		}
	}
	for i, w := range found {
		found[i] = strconv.Quote(w)
	}
	return found
}

// didYouMean is the line an error gets for its suggestions.
func didYouMean(suggestions []string) string {
	if len(suggestions) == 0 {
		return ""
	}
	return "\nDid you mean?  " + strings.Join(suggestions, "\n               ")
}

func normalizeWord(s string) string { return strings.ReplaceAll(strings.ToLower(s), "@", "") }

func jaro(s1, s2 string) float64 {
	a, b := []rune(s1), []rune(s2)
	if len(a) > len(b) {
		a, b = b, a
	}
	r := max(len(b)/2-1, 0)
	flags1, flags2 := make([]bool, len(a)), make([]bool, len(b))
	m := 0.0
	for i := range a {
		for j := max(i-r, 0); j <= i+r && j < len(b); j++ {
			if !flags2[j] && a[i] == b[j] {
				flags1[i], flags2[j] = true, true
				m++
				break
			}
		}
	}
	if m == 0 {
		return 0
	}
	t, k := 0.0, 0
	for i := range a {
		if !flags1[i] {
			continue
		}
		index := k
		for j := k; j < len(b); j++ {
			index = j
			if flags2[j] {
				k = j + 1
				break
			}
		}
		if a[i] != b[index] {
			t++
		}
	}
	t = math.Floor(t / 2)
	return (m/float64(len(a)) + m/float64(len(b)) + (m-t)/m) / 3
}

func jaroWinkler(s1, s2 string) float64 {
	d := jaro(s1, s2)
	if d <= 0.7 {
		return d
	}
	a, b := []rune(s1), []rune(s2)
	prefix := 0
	for i := 0; i < len(a) && i < len(b) && i < 4 && a[i] == b[i]; i++ {
		prefix++
	}
	return d + float64(prefix)*0.1*(1-d)
}

func levenshtein(s1, s2 string) int {
	a, b := []rune(s1), []rune(s2)
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	d := make([]int, len(b)+1)
	for j := range d {
		d[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := d[0]
		d[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur := min(d[j]+1, d[j-1]+1, prev+cost)
			prev, d[j] = d[j], cur
		}
	}
	return d[len(b)]
}

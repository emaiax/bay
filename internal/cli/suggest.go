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
	typed := normalizeWord(input)
	threshold := 0.77
	if len([]rune(typed)) > 3 {
		threshold = 0.834
	}
	var words []string
	for _, word := range dictionary {
		if jaroWinkler(normalizeWord(word), typed) >= threshold && word != input {
			words = append(words, word)
		}
	}
	slices.SortStableFunc(words, func(left, right string) int {
		leftScore, rightScore := jaroWinkler(left, typed), jaroWinkler(right, typed)
		switch {
		case leftScore > rightScore:
			return -1
		case leftScore < rightScore:
			return 1
		}
		return 0
	})
	typos := int(math.Ceil(float64(len([]rune(typed))) * 0.25))
	var found []string
	for _, word := range words {
		if levenshtein(normalizeWord(word), typed) <= typos {
			found = append(found, word)
		}
	}
	if len(found) == 0 {
		for _, word := range words {
			normalized := normalizeWord(word)
			if levenshtein(normalized, typed) < min(len([]rune(typed)), len([]rune(normalized))) {
				found = []string{word}
				break
			}
		}
	}
	for i, word := range found {
		found[i] = strconv.Quote(word)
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

func normalizeWord(word string) string { return strings.ReplaceAll(strings.ToLower(word), "@", "") }

func jaro(first, second string) float64 {
	shorter, longer := []rune(first), []rune(second)
	if len(shorter) > len(longer) {
		shorter, longer = longer, shorter
	}
	window := max(len(longer)/2-1, 0)
	flags1, flags2 := make([]bool, len(shorter)), make([]bool, len(longer))
	matches := 0.0
	for i := range shorter {
		for j := max(i-window, 0); j <= i+window && j < len(longer); j++ {
			if !flags2[j] && shorter[i] == longer[j] {
				flags1[i], flags2[j] = true, true
				matches++
				break
			}
		}
	}
	if matches == 0 {
		return 0
	}
	transpositions, next := 0.0, 0
	for i := range shorter {
		if !flags1[i] {
			continue
		}
		index := next
		for j := next; j < len(longer); j++ {
			index = j
			if flags2[j] {
				next = j + 1
				break
			}
		}
		if shorter[i] != longer[index] {
			transpositions++
		}
	}
	transpositions = math.Floor(transpositions / 2)
	return (matches/float64(len(shorter)) + matches/float64(len(longer)) + (matches-transpositions)/matches) / 3
}

func jaroWinkler(first, second string) float64 {
	similarity := jaro(first, second)
	if similarity <= 0.7 {
		return similarity
	}
	firstRunes, secondRunes := []rune(first), []rune(second)
	prefix := 0
	for i := 0; i < len(firstRunes) && i < len(secondRunes) && i < 4 && firstRunes[i] == secondRunes[i]; i++ {
		prefix++
	}
	return similarity + float64(prefix)*0.1*(1-similarity)
}

func levenshtein(first, second string) int {
	firstRunes, secondRunes := []rune(first), []rune(second)
	if len(firstRunes) == 0 {
		return len(secondRunes)
	}
	if len(secondRunes) == 0 {
		return len(firstRunes)
	}
	row := make([]int, len(secondRunes)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(firstRunes); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(secondRunes); j++ {
			cost := 1
			if firstRunes[i-1] == secondRunes[j-1] {
				cost = 0
			}
			cur := min(row[j]+1, row[j-1]+1, prev+cost)
			prev, row[j] = row[j], cur
		}
	}
	return row[len(secondRunes)]
}

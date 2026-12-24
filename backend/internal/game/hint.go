package game

import (
	"strings"
	"unicode"
)

// Hint is the same for all the players. Only the fields its kind needs are set.
type Hint struct {
	Kind    string `json:"kind"` // word, length or initial
	Score   *Score `json:"score,omitempty"`
	Length  int    `json:"length,omitempty"`
	Initial string `json:"initial,omitempty"`
}

// Hints are given in this order: they point in a direction first, and only talk
// about the word itself at the end.
func (p *Puzzle) Hints() []Hint {
	letters := []rune(p.Secret)
	return []Hint{
		{Kind: "word", Score: p.neighbour(400, 600)},
		{Kind: "word", Score: p.neighbour(740, 880)},
		{Kind: "length", Length: len(letters)},
		{Kind: "initial", Initial: string(unicode.ToUpper(letters[0]))},
	}
}

// neighbour returns a word ranked between low and high, near the middle. It
// prefers the words of secrets.txt: they are common nouns, fit for all ages.
func (p *Puzzle) neighbour(low, high int) *Score {
	middle := (low + high) / 2
	best, bestCost := -1, 0
	for i, rank := range p.ranks {
		if rank < low || rank > high || len(p.model.words[i]) < 4 || p.givesAway(p.model.words[i]) {
			continue
		}
		cost := max(rank-middle, middle-rank)
		if !p.model.isSecret[i] {
			cost += Found + i // else the most frequent word
		}
		if best < 0 || cost < bestCost || cost == bestCost && i < best {
			best, bestCost = i, cost
		}
	}
	if best < 0 { // cannot happen with a real vocabulary
		return &p.Closest[len(p.Closest)-1]
	}
	s := p.score(best)
	return &s
}

// givesAway tells whether word looks like the secret: a plural, a verb of the
// same family, a compound...
func (p *Puzzle) givesAway(word string) bool {
	a, b := fold(word), fold(p.Secret)
	if strings.Contains(a, b) || strings.Contains(b, a) {
		return true
	}
	same := 0
	for same < min(len(a), len(b)) && a[same] == b[same] {
		same++
	}
	return same >= 4 || same == 3 && min(len(a), len(b)) <= 5
}

func (m *Model) markSecrets() {
	m.isSecret = make([]bool, len(m.words))
	for _, w := range m.Secrets {
		m.isSecret[m.exact[w]] = true
	}
}

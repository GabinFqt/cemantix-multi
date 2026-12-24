package game

import (
	"strings"
	"unicode"
)

// Hint helps to find the secret. Only the fields its kind needs are set.
type Hint struct {
	Kind    string `json:"kind"` // word, length, riddle or initial
	Score   *Score `json:"score,omitempty"`
	Length  int    `json:"length,omitempty"`
	Riddle  string `json:"riddle,omitempty"`
	Initial string `json:"initial,omitempty"`
}

// LengthHint tells how many letters the secret has.
func (p *Puzzle) LengthHint() Hint {
	return Hint{Kind: "length", Length: len([]rune(p.Secret))}
}

// RiddleHint gives a riddle, or the first letter of a secret that has none.
func (p *Puzzle) RiddleHint() Hint {
	if riddle := p.model.riddles[p.Secret]; riddle != "" {
		return Hint{Kind: "riddle", Riddle: riddle}
	}
	return Hint{Kind: "initial", Initial: string(unicode.ToUpper([]rune(p.Secret)[0]))}
}

// WordHint gives a word ranked between low and high, near the middle, that is
// not known, nor another form of a known one: they share its rank. It prefers the words of secrets.txt: they are common nouns,
// fit for all ages. It returns false if there is no such word.
func (p *Puzzle) WordHint(low, high int, known func(rank int) bool) (Hint, bool) {
	middle := (low + high) / 2
	best, bestCost := -1, 0
	for i, rank := range p.ranks {
		word := p.model.words[i]
		if rank < low || rank > high || len(word) < 4 || p.givesAway(word) || known(rank) {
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
	if best < 0 {
		return Hint{}, false
	}
	s := p.score(best)
	return Hint{Kind: "word", Score: &s}, true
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

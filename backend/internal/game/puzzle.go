package game

import (
	"cmp"
	"math"
	"slices"
)

const (
	// Found is the rank of the secret word. The closest other word has rank 999,
	// and so on down to 1. Rank 0 is for all the words that are further away.
	// All the forms of a word (plural, feminine, conjugation) share the rank and
	// the degrees of the closest one.
	Found = 1000

	maxLetters = 30
)

// Score is what a player learns about a word.
type Score struct {
	Word string  `json:"word"`
	Temp float64 `json:"temp"`
	Rank int     `json:"rank"`
}

// Puzzle is a secret word to find.
type Puzzle struct {
	Secret string

	model  *Model
	secret int
	ranks  map[int]int     // by index of the word, without rank 0
	temps  map[int]float64 // degrees of each ranked family of words
	// Closest holds the words nearest to the secret, for the end of the game.
	Closest []Score
}

const closest = 12

// NewPuzzle ranks the words around secret, which must be a word of the model.
func (m *Model) NewPuzzle(secret string) *Puzzle {
	p := &Puzzle{Secret: secret, model: m, secret: m.exact[secret], ranks: map[int]int{}, temps: map[int]float64{}}
	type near struct {
		word int
		temp float64
	}
	all := make([]near, len(m.words))
	for i := range all {
		all[i] = near{i, m.temp(i, p.secret)}
	}
	all[p.secret].temp = math.Inf(1) // first, whatever the rounding
	sort := func() {
		slices.SortFunc(all, func(a, b near) int {
			return cmp.Or(cmp.Compare(b.temp, a.temp), cmp.Compare(a.word, b.word))
		})
	}
	sort()
	if l, ok := m.links[secret]; ok {
		// The best degrees of each family, the closest first.
		best, order := map[int]float64{}, []float64{}
		for _, w := range all[1:] {
			if f := m.family[w.word]; best[f] == 0 {
				best[f] = w.temp
				order = append(order, w.temp)
			}
		}
		raised := l.raise(best, order)
		for i := range all[1:] {
			all[i+1].temp += raised[m.family[all[i+1].word]]
		}
		sort()
	}
	p.ranks[p.secret] = Found
	next, families := Found-1, map[int]int{}
	for _, w := range all[1:] {
		family := m.family[w.word]
		rank, seen := families[family]
		if !seen {
			if next == 0 {
				continue // still looking for other forms of the ranked words
			}
			rank, next = next, next-1
			families[family], p.temps[family] = rank, w.temp
		}
		p.ranks[w.word] = rank
		if !seen && family != m.family[p.secret] && len(p.Closest) < closest {
			p.Closest = append(p.Closest, p.score(w.word))
		}
	}
	return p
}

// Try scores a word as typed by a player. It returns false, with the word tidied
// up, if there is no such word.
func (p *Puzzle) Try(typed string) (Score, bool) {
	word := tidy(typed)
	if n := len([]rune(word)); n == 0 || n > maxLetters {
		return Score{Word: string([]rune(word)[:min(n, maxLetters)])}, false
	}
	// "peche" must find "pêche" even though other words could be meant.
	if word == fold(word) && word == fold(p.Secret) {
		return p.score(p.secret), true
	}
	i, ok := p.model.find(word)
	if !ok {
		return Score{Word: word}, false
	}
	return p.score(i), true
}

func (p *Puzzle) score(i int) Score {
	temp, ranked := p.temps[p.model.family[i]]
	if !ranked || i == p.secret {
		temp = p.model.temp(i, p.secret)
	}
	return Score{p.model.words[i], math.Round(100*temp) / 100, p.ranks[i]}
}

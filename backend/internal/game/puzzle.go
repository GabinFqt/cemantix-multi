package game

import (
	"cmp"
	"math"
	"slices"
)

const (
	// Found is the rank of the secret word. The closest other word has rank 999,
	// and so on down to 1. Rank 0 is for all the words that are further away.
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
	ranks  map[int]int
	// Closest holds the words nearest to the secret, for the end of the game.
	Closest []Score
}

const closest = 12

// NewPuzzle ranks the words around secret, which must be a word of the model.
func (m *Model) NewPuzzle(secret string) *Puzzle {
	p := &Puzzle{Secret: secret, model: m, secret: m.exact[secret], ranks: make(map[int]int, Found)}
	type near struct {
		word int
		temp float64
	}
	all := make([]near, len(m.words))
	for i := range all {
		all[i] = near{i, m.temp(i, p.secret)}
	}
	all[p.secret].temp = math.Inf(1) // first, whatever the rounding
	slices.SortFunc(all, func(a, b near) int {
		return cmp.Or(cmp.Compare(b.temp, a.temp), cmp.Compare(a.word, b.word))
	})
	for i, w := range all[:min(len(all), Found)] {
		p.ranks[w.word] = Found - i
	}
	for _, w := range all[1:min(len(all), closest+1)] {
		p.Closest = append(p.Closest, p.score(w.word))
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
	temp := math.Round(100*p.model.temp(i, p.secret)) / 100
	return Score{p.model.words[i], temp, p.ranks[i]}
}

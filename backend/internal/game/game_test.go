package game

import (
	"slices"
	"sync"
	"testing"
)

var once = sync.OnceValues(Load)

func load(t testing.TB) *Model {
	t.Helper()
	m, err := once()
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func try(t *testing.T, p *Puzzle, typed string) Score {
	t.Helper()
	s, ok := p.Try(typed)
	if !ok {
		t.Fatalf("%q is unknown", typed)
	}
	return s
}

func TestCloserMeaningIsWarmer(t *testing.T) {
	m := load(t)
	for _, c := range [][3]string{{"chat", "chien", "voiture"}, {"pluie", "orage", "ordinateur"}, {"pain", "boulanger", "avion"}, {"roi", "reine", "vélo"}} {
		p := m.NewPuzzle(c[0])
		near, far := try(t, p, c[1]), try(t, p, c[2])
		if near.Temp <= far.Temp || near.Rank == 0 || far.Rank != 0 {
			t.Errorf("%s: %+v must beat %+v", c[0], near, far)
		}
	}
}

func TestRanks(t *testing.T) {
	p := load(t).NewPuzzle("chat")
	if s := try(t, p, "chat"); s.Rank != Found || s.Temp != 100 {
		t.Errorf("the secret itself scores %+v", s)
	}
	if len(p.ranks) != Found || p.Closest[0].Rank != Found-1 || len(p.Closest) != closest {
		t.Errorf("%d ranks, closest %+v", len(p.ranks), p.Closest)
	}
}

func TestTypingIsForgiven(t *testing.T) {
	m := load(t)
	for typed, secret := range map[string]string{
		"ecole": "école", "École ": "école", "peche": "pêche", "cœur": "coeur", "ILE": "île", "noel": "noël", "Forêt.": "forêt",
	} {
		if s := try(t, m.NewPuzzle(secret), typed); s.Rank != Found {
			t.Errorf("%q must find %q, got %+v", typed, secret, s)
		}
	}
	p := m.NewPuzzle("chat")
	for _, typed := range []string{"", "  ", "xqzt", "-", "deux mots", "\xff", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		if s, ok := p.Try(typed); ok {
			t.Errorf("%q must be refused, got %+v", typed, s)
		}
	}
}

func TestEverySecretCanBePlayed(t *testing.T) {
	m := load(t)
	if len(m.Secrets) < 400 {
		t.Errorf("only %d secrets", len(m.Secrets))
	}
	if !slices.IsSortedFunc(m.NewPuzzle(m.Secrets[0]).Closest, func(a, b Score) int { return b.Rank - a.Rank }) {
		t.Error("the closest words must be sorted")
	}
}

func BenchmarkNewPuzzle(b *testing.B) {
	m := load(b)
	for b.Loop() {
		m.NewPuzzle("chat")
	}
}

func TestHintsHelpWithoutGivingTheAnswer(t *testing.T) {
	m := load(t)
	check := func(t *testing.T, secret string) {
		t.Parallel()
		p := m.NewPuzzle(secret)
		h := p.Hints()
		if len(h) != 4 || h[2].Length != len([]rune(p.Secret)) || h[3].Initial == "" {
			t.Fatalf("%s: %+v", p.Secret, h)
		}
		warm, hot := h[0].Score, h[1].Score
		if warm.Rank < 400 || warm.Rank > 600 || hot.Rank < 740 || hot.Rank > 880 {
			t.Errorf("%s: %+v then %+v", p.Secret, warm, hot)
		}
		if p.givesAway(warm.Word) || p.givesAway(hot.Word) {
			t.Errorf("%s: %s or %s gives it away", p.Secret, warm.Word, hot.Word)
		}
	}
	for i := 0; i < len(m.Secrets); i += 12 {
		t.Run(m.Secrets[i], func(t *testing.T) { check(t, m.Secrets[i]) })
	}
	p := m.NewPuzzle("chat")
	for word, want := range map[string]bool{"chats": true, "chaton": true, "chatte": true, "chien": false, "matou": false} {
		if p.givesAway(word) != want {
			t.Errorf("givesAway(%s) = %v", word, !want)
		}
	}
	if h := m.NewPuzzle("école").Hints(); h[3].Initial != "É" {
		t.Errorf("initial: %+v", h[3])
	}
}

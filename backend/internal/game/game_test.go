package game

import (
	"flag"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode"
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
	used, temps := map[int]bool{}, [Found + 1]float64{}
	for i, rank := range p.ranks {
		s := p.score(i)
		if used[rank] && s.Temp != temps[rank] {
			t.Errorf("%+v does not have the degrees of its rank, %v", s, temps[rank])
		}
		used[rank], temps[rank] = true, s.Temp
	}
	if !slices.IsSorted(temps[1:]) {
		t.Error("the degrees must follow the ranks")
	}
	if len(used) != Found || used[0] || len(p.Closest) != closest {
		t.Errorf("%d ranks, closest %+v", len(used), p.Closest)
	}
}

func TestFormsOfAWordShareTheirScore(t *testing.T) {
	m := load(t)
	for secret, forms := range map[string][]string{
		"musique": {"musical", "musicale", "musicaux", "musicales"},
		"cadeau":  {"offrir", "offrez", "offert"},
		"chat":    {"chien", "chiens"},
	} {
		p := m.NewPuzzle(secret)
		want := try(t, p, forms[0])
		for _, form := range forms[1:] {
			if s := try(t, p, form); s.Rank != want.Rank || s.Rank == 0 || s.Temp != want.Temp {
				t.Errorf("%s: %+v and %+v", secret, want, s)
			}
		}
		families := map[int]bool{m.family[p.secret]: true}
		for _, s := range p.Closest {
			if f := m.family[m.exact[s.Word]]; families[f] {
				t.Errorf("%s: %q comes twice in %+v", secret, s.Word, p.Closest)
			} else {
				families[f] = true
			}
		}
	}
	// Only the secret itself wins, and different words stay different.
	p := m.NewPuzzle("porte")
	if s := try(t, p, "portes"); s.Rank == Found || s.Rank == 0 {
		t.Errorf("the plural of the secret: %+v", s)
	}
	if m.family[m.exact["porte"]] == m.family[m.exact["porter"]] {
		t.Error("porte is not porter")
	}
}

var allLinks = flag.Bool("links", false, "check the links of every secret")

func TestLinks(t *testing.T) {
	m := load(t)
	for secret := range m.links {
		if !slices.Contains(m.Secrets, secret) {
			t.Errorf("%s has links but is not in secrets.txt", secret)
		}
	}
	check := func(t *testing.T, secret string) {
		t.Parallel()
		l, p := m.links[secret], m.NewPuzzle(secret)
		best := map[int]Score{}
		for i := range p.ranks {
			if s := p.score(i); s.Temp > best[m.family[i]].Temp {
				best[m.family[i]] = s
			}
		}
		atLeast := func(families []int, low int) {
			for _, f := range families {
				if best[f].Rank < low {
					t.Errorf("%s: %+v is under %d", secret, best[f], low)
				}
			}
		}
		atLeast(l.strong, 900)
		atLeast(l.fair, 700)
		for _, a := range p.Closest {
			if a.Temp >= 100 || a.Temp < p.Closest[len(p.Closest)-1].Temp {
				t.Errorf("%s: the degrees must follow the ranks: %+v", secret, p.Closest)
			}
		}
	}
	step := 12 // all of them would be slow with -race: test.sh does it apart
	if *allLinks {
		step = 1
	}
	for i := 0; i < len(m.Secrets); i += step {
		t.Run(m.Secrets[i], func(t *testing.T) { check(t, m.Secrets[i]) })
	}
	for _, file := range []string{"xqzt: chat", "chat: xqzt", "chat: chats", "chat: chien / chiens", "chat: chien\nchat: souris"} {
		if _, err := m.parseLinks(file); err == nil {
			t.Errorf("%q must be refused", file)
		}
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
		for _, r := range [][2]int{{100, 220}, {440, 560}, {740, 860}, {880, 930}} {
			first, ok := p.WordHint(r[0], r[1], func(int) bool { return false })
			if !ok || first.Score.Rank < r[0] || first.Score.Rank > r[1] || p.givesAway(first.Score.Word) {
				t.Errorf("%s, %v: %+v", secret, r, first.Score)
				continue
			}
			next, ok := p.WordHint(r[0], r[1], func(rank int) bool { return rank == first.Score.Rank })
			if !ok || next.Score.Rank == first.Score.Rank {
				t.Errorf("%s, %v: %+v again", secret, r, next.Score)
			}
		}
		if h := p.LengthHint(); h.Length != len([]rune(secret)) {
			t.Errorf("%s: %+v", secret, h)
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
}

func TestRiddles(t *testing.T) {
	m := load(t)
	for _, secret := range m.Secrets {
		riddle := m.riddles[secret]
		if riddle == "" || len([]rune(riddle)) > 90 {
			t.Errorf("%s: riddle %q", secret, riddle)
		}
		for _, word := range strings.FieldsFunc(tidy(riddle), func(r rune) bool { return !unicode.IsLetter(r) }) {
			if fold(word) == fold(secret) || len(word) >= 4 && (&Puzzle{Secret: secret}).givesAway(word) && strings.HasPrefix(fold(word), fold(secret)[:min(4, len(fold(secret)))]) {
				t.Errorf("%s: %q gives it away in %q", secret, word, riddle)
			}
		}
	}
	p := m.NewPuzzle("école")
	if h := p.RiddleHint(); h.Kind != "riddle" || h.Riddle == "" {
		t.Errorf("riddle: %+v", h)
	}
	p.model = &Model{}
	if h := p.RiddleHint(); h.Kind != "initial" || h.Initial != "É" {
		t.Errorf("a secret without a riddle: %+v", h)
	}
}

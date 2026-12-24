package room

import (
	"slices"
	"time"

	"cemantix/internal/game"
)

// This file is what makes a game lively: hints that come with time, and news of
// what the others are up to.

// Pace is how often hints come.
type Pace string

const (
	NoHints Pace = "none"
	Normal  Pace = "normal"
	Fast    Pace = "fast"
)

var paces = map[Pace]time.Duration{NoHints: 0, Normal: 3 * time.Minute, Fast: 90 * time.Second}

// Same thresholds as the colours of the client: see heat.ts.
const (
	hot     = 700
	burning = 950
)

// news is one line about the game. It never tells a word that a player tried.
type news struct {
	Seq    int    `json:"seq"`
	Kind   string `json:"kind"` // lead, hot, burning, hint or noHint
	Player string `json:"player,omitempty"`
	Rank   int    `json:"rank,omitempty"`
	// To holds the IDs of the players who got the hint, if not everybody did.
	To []string `json:"to,omitempty"`
}

// maxNews is enough for a client that missed a few states.
const maxNews = 5

func (r *Room) announce(n news) {
	r.seq++
	n.Seq = r.seq
	r.news = append(r.news, n)
	r.news = r.news[max(0, len(r.news)-maxNews):]
}

// A game has this many hints: words for those who need them, then the length and
// a riddle for everybody.
const (
	wordHints = 2
	allHints  = wordHints + 2
)

const (
	// behind is how far from the leader a player starts to need help.
	behind = 50
	// lukewarm is the least useful rank to be told about. Under it, even the
	// leader is lost.
	lukewarm = 500
	// closeEnough is the rank from which a player needs no word.
	closeEnough = 880
	// spread is how far from the ideal rank a hint may be, to find a nice word.
	spread = 60
)

// nextHint returns when the next hint is due, or false if there is none.
func (r *Room) nextHint() (time.Time, bool) {
	every := paces[r.pace]
	if r.phase != Playing || every == 0 || r.given >= allHints {
		return time.Time{}, false
	}
	return r.started.Add(time.Duration(r.given+1) * every), true
}

// giveHints reveals the hints that are due, and plans the next one.
func (r *Room) giveHints() (changed bool) {
	r.stopTimer()
	for {
		due, ok := r.nextHint()
		if !ok {
			return changed
		}
		if wait := due.Sub(r.now()); wait > 0 {
			puzzle := r.puzzle
			r.timer = time.AfterFunc(wait+time.Millisecond, func() {
				r.mu.Lock()
				defer r.mu.Unlock()
				if r.puzzle == puzzle && r.giveHints() {
					r.broadcast()
				}
			})
			return changed
		}
		r.given++
		switch r.given {
		case wordHints + 1:
			r.shared = append(r.shared, r.puzzle.LengthHint())
			r.announce(news{Kind: "hint"})
		case allHints:
			r.shared = append(r.shared, r.puzzle.RiddleHint())
			r.announce(news{Kind: "hint"})
		default:
			r.giveWords()
		}
		changed = true
	}
}

// giveWords gives a word to the players in trouble. It leads halfway to the
// leader, never as far: help must not win the game. When nobody is far behind,
// or when even the leader is lost, everybody gets the same word instead.
func (r *Room) giveWords() {
	lead, top := 0, 0
	for _, p := range r.players {
		lead, top = max(lead, p.best()), max(top, p.reach())
	}
	n := news{Kind: "hint"}
	give := func(p *Player, h game.Hint) {
		p.words = append(p.words, h)
		n.To = append(n.To, p.ID)
	}
	for _, p := range r.players {
		if lead < lukewarm || p.best() >= lead-behind {
			continue
		}
		middle := (p.reach() + lead) / 2
		if h, ok := r.puzzle.WordHint(max(p.reach()+1, middle-spread), min(lead-1, middle+spread), p.knows); ok {
			give(p, h)
		}
	}
	if len(n.To) == 0 && top < closeEnough {
		middle := max(lukewarm, top+(burning-top)/3)
		known := func(rank int) bool {
			return slices.ContainsFunc(r.players, func(p *Player) bool { return p.knows(rank) })
		}
		if h, ok := r.puzzle.WordHint(max(top+1, middle-spread), middle+spread, known); ok {
			for _, p := range r.players {
				give(p, h)
			}
		}
	}
	if len(n.To) == 0 {
		n.Kind = "noHint"
	} else if len(n.To) == len(r.players) {
		n.To = nil // for everybody
	}
	r.announce(n)
}

// best is the rank of the closest word of p, 0 without any in the top 1000.
func (p *Player) best() int {
	if len(p.tries) == 0 {
		return 0
	}
	return p.tries[0].Rank
}

// reach is the best rank that p knows of, from their words or from a hint.
func (p *Player) reach() int {
	rank := p.best()
	for _, h := range p.words {
		rank = max(rank, h.Score.Rank)
	}
	return rank
}

// knows tells whether p has tried the word of that rank, or was given it.
func (p *Player) knows(rank int) bool {
	return slices.ContainsFunc(p.tries, func(t try) bool { return t.Rank == rank }) ||
		slices.ContainsFunc(p.words, func(h game.Hint) bool { return h.Score.Rank == rank })
}

func (r *Room) stopTimer() {
	if r.timer != nil {
		r.timer.Stop()
	}
}

// leader returns the player who is alone in front, among those in the top 1000.
func (r *Room) leader() (first *Player) {
	tied := false
	for _, p := range r.players {
		if len(p.tries) == 0 || p.tries[0].Rank == 0 {
			continue
		}
		switch {
		case first == nil || p.tries[0].Rank > first.tries[0].Rank:
			first, tied = p, false
		case p.tries[0].Rank == first.tries[0].Rank:
			tied = true
		}
	}
	if tied {
		return nil
	}
	return first
}

// report announces what a guess of p changed, if it is worth it: one line at
// most, and only when p did better than before.
func (r *Room) report(p, leaderBefore *Player, rankBefore int) {
	rank := p.tries[0].Rank
	n := news{Player: p.ID, Rank: rank}
	switch {
	case rank <= rankBefore:
		return
	case rank >= burning && rankBefore < burning:
		n.Kind = "burning"
	case r.leader() == p && leaderBefore != nil && leaderBefore != p:
		n.Kind = "lead"
	case rank >= hot && rankBefore < hot:
		n.Kind = "hot"
	default:
		return
	}
	r.announce(n)
}

// award is a title given at the end, for fun. Words are no longer secret then.
type award struct {
	Kind   string  `json:"kind"` // tries, comeback or furthest
	Player string  `json:"player"`
	Name   string  `json:"name"` // the player may leave before the others read this
	Word   string  `json:"word,omitempty"`
	Value  int     `json:"value,omitempty"`
	Temp   float64 `json:"temp,omitempty"`
}

const (
	minTries    = 5   // to be called talkative
	minComeback = 200 // to be called a comeback
)

// awards needs at least two players who tried something: alone, you would win
// them all.
func (r *Room) awards() []award {
	most, comeback, furthest := award{Kind: "tries", Value: minTries - 1}, award{Kind: "comeback", Value: minComeback - 1}, award{Kind: "furthest", Temp: 101}
	active := 0
	for _, p := range r.players {
		if len(p.tries) == 0 {
			continue
		}
		active++
		give := func(a *award, word string, value int, temp float64) {
			a.Player, a.Name, a.Word, a.Value, a.Temp = p.ID, p.name, word, value, temp
		}
		if n := len(p.tries); n > most.Value {
			give(&most, "", n, 0)
		} else if n == most.Value {
			most.Player = "" // a tie
		}
		inOrder := make([]try, len(p.tries))
		for _, t := range p.tries {
			inOrder[t.N-1] = t
		}
		best := 0
		for i, t := range inOrder {
			// The first word is luck, and the winning one has its own title.
			if jump := t.Rank - best; i > 0 && t.Rank != game.Found && jump > comeback.Value {
				give(&comeback, t.Word, jump, 0)
			}
			best = max(best, t.Rank)
			if t.Temp < furthest.Temp {
				give(&furthest, t.Word, 0, t.Temp)
			}
		}
	}
	out := []award{}
	if active < 2 {
		return out
	}
	for _, a := range []award{comeback, most, furthest} {
		if a.Player != "" {
			out = append(out, a)
		}
	}
	return out
}

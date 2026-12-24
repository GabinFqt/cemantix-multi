package room

import (
	"cmp"
	"encoding/json"
	"log"
	"slices"

	"cemantix/internal/game"
)

// The types below are the messages sent to clients, mirrored in the web client
// by src/net/protocol.ts. Each player gets their own view of the room: during a
// game they see how close the others are, but never which words they tried.

type view struct {
	Type    string       `json:"type"`
	Code    string       `json:"code"`
	Phase   Phase        `json:"phase"`
	You     string       `json:"you"`
	Host    string       `json:"host"`
	Players []playerView `json:"players"`
	Tries   []try        `json:"tries,omitempty"`
	Last    *attempt     `json:"last,omitempty"`
	Result  *result      `json:"result,omitempty"`
	Pace    Pace         `json:"pace"`
	Hints   []game.Hint  `json:"hints,omitempty"`
	HintMs  int64        `json:"hintMs,omitempty"` // until the next hint, if there is one
	News    []news       `json:"news,omitempty"`
	Acked   int64        `json:"acked"` // the last guess of yours that arrived
}

type playerView struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Color  int      `json:"color"`
	Online bool     `json:"online"`
	Wins   int      `json:"wins"`
	Tries  int      `json:"tries"`
	Best   *closest `json:"best,omitempty"`
}

type closest struct {
	Temp float64 `json:"temp"`
	Rank int     `json:"rank"`
}

// try is a scored guess. N counts from 1, in the order they were made.
type try struct {
	game.Score
	N int `json:"n"`
}

// compare sorts tries from the closest to the furthest.
func (t try) compare(other try) int {
	return cmp.Or(cmp.Compare(other.Rank, t.Rank), cmp.Compare(other.Temp, t.Temp), cmp.Compare(t.N, other.N))
}

// attempt tells a player what became of the last word they sent.
type attempt struct {
	Seq    int    `json:"seq"`
	Status string `json:"status"` // scored, repeated or unknown
	Word   string `json:"word"`
}

// result sums a finished game up, for everybody.
type result struct {
	Secret  string       `json:"secret"`
	Winner  string       `json:"winner,omitempty"` // absent if the host gave up
	Name    string       `json:"name,omitempty"`   // the winner may leave before the others read this
	Tries   int          `json:"tries,omitempty"`
	Seconds int          `json:"seconds"`
	Closest []game.Score `json:"closest"`
	Boards  []board      `json:"boards"`
	Hints   int          `json:"hints,omitempty"` // that the winner got
	Awards  []award      `json:"awards"`
}

// board shows the best words of a player, once they are no longer secret.
type board struct {
	Player string `json:"player"`
	Best   []try  `json:"best"`
}

const boardWords = 3

func (r *Room) newResult(winner *Player) *result {
	res := &result{
		Secret: r.puzzle.Secret, Closest: r.puzzle.Closest,
		Seconds: int(r.now().Sub(r.started).Seconds()), Boards: []board{},
		Awards: r.awards(),
	}
	if winner != nil {
		res.Winner, res.Name, res.Tries = winner.ID, winner.name, len(winner.tries)
		res.Hints = len(winner.words) + len(r.shared)
	}
	for _, p := range r.players {
		best := p.tries
		if p == winner {
			best = best[1:] // the secret itself says nothing new
		}
		if len(best) > 0 {
			res.Boards = append(res.Boards, board{p.ID, best[:min(len(best), boardWords)]})
		}
	}
	return res
}

func (r *Room) broadcast() {
	base := view{Type: "state", Code: r.Code, Phase: r.phase, Result: r.result, Pace: r.pace}
	if r.phase == Playing {
		base.News = r.news
		if due, ok := r.nextHint(); ok {
			base.HintMs = max(1, due.Sub(r.now()).Milliseconds())
		}
	}
	if r.host != nil {
		base.Host = r.host.ID
	}
	for _, p := range r.players {
		v := playerView{ID: p.ID, Name: p.name, Color: p.color, Online: p.conn != nil, Wins: p.wins, Tries: len(p.tries)}
		if len(p.tries) > 0 {
			v.Best = &closest{p.tries[0].Temp, p.tries[0].Rank}
		}
		base.Players = append(base.Players, v)
	}
	for _, p := range r.players {
		if p.conn == nil {
			continue
		}
		v := base
		v.You, v.Acked = p.ID, p.acked
		if r.phase == Playing {
			v.Tries, v.Last = p.tries, p.last
			v.Hints = slices.Concat(p.words, r.shared)
		}
		message, err := json.Marshal(v)
		if err != nil {
			log.Printf("room %s: encoding the state: %v", r.Code, err)
			return
		}
		p.conn.Send(message)
	}
}

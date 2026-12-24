// Package room runs the games: who plays, who sees what, and who wins.
package room

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math/big"
	mathrand "math/rand/v2"
	"slices"
	"strings"
	"sync"
	"time"

	"cemantix/internal/game"
)

const (
	maxPlayers = 12
	maxName    = 14
	// maxTries bounds the memory and the messages of a player who never stops.
	maxTries = 1000

	// hostAbsence is how long a disconnected host keeps their powers.
	hostAbsence = 30 * time.Second
	// absence is how long a disconnected player keeps their seat and their
	// victories between two games. During a game nobody loses their seat.
	absence = 5 * time.Minute
	// abandon is how long a room survives with nobody connected.
	abandon = 30 * time.Minute
)

var ErrFull = errors.New("room is full")

// Phase is the stage a room is in.
type Phase string

const (
	Lobby   Phase = "lobby"
	Playing Phase = "playing"
	Ended   Phase = "ended"
)

// Conn is a player's connection. Neither method may block.
type Conn interface {
	Send(message []byte)
	// Close ends the connection because the player opened another one, or left.
	Close()
}

// Player is a seat in a room. It outlives connections: whoever holds the token
// gets the same seat, with the same guesses, back.
type Player struct {
	ID    string
	token string // secret: never sent to other players
	name  string
	color int
	conn  Conn
	gone  time.Time // when conn was lost
	wins  int
	tries []try       // the closest first
	words []game.Hint // given to this player
	last  *attempt
	acked int64 // ID of the last guess received
}

// Room is safe for concurrent use.
type Room struct {
	Code string

	mu      sync.Mutex
	phase   Phase
	model   *game.Model
	players []*Player
	host    *Player
	puzzle  *game.Puzzle
	used    map[string]bool // secrets already played here
	started time.Time
	result  *result
	pace    Pace
	given   int         // how many hints have been revealed
	shared  []game.Hint // those for everybody, after the words
	timer   *time.Timer // for the next hint
	news    []news
	seq     int       // of the last news
	idle    time.Time // since when nobody is connected, zero if somebody is
	now     func() time.Time
}

func newRoom(code string, model *game.Model, now func() time.Time) *Room {
	return &Room{Code: code, phase: Lobby, pace: Normal, model: model, used: map[string]bool{}, idle: now(), now: now}
}

// Join adds a player, even during a game, and returns their secret token.
func (r *Room) Join(name string) (token string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.players) >= maxPlayers {
		return "", ErrFull
	}
	p := &Player{ID: randomHex(4), token: randomHex(16), color: r.freeColor(), gone: r.now()}
	if p.name = cleanName(name); p.name == "" {
		p.name = r.freeName()
	}
	r.players = append(r.players, p)
	if r.host == nil {
		r.host = p
	}
	r.broadcast()
	return p.token, nil
}

// Connect attaches a connection to the player who holds the token. A previous
// connection of that player is closed.
func (r *Room) Connect(token string, conn Conn) (*Player, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.players, func(p *Player) bool { return p.token == token })
	if i < 0 {
		return nil, false
	}
	p := r.players[i]
	if p.conn != nil {
		p.conn.Close()
	}
	p.conn, r.idle = conn, time.Time{}
	r.broadcast()
	return p, true
}

// Disconnect detaches conn, unless the player has already replaced it.
func (r *Room) Disconnect(p *Player, conn Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p.conn != conn {
		return
	}
	p.conn, p.gone = nil, r.now()
	if r.connected() == 0 {
		r.idle = r.now()
	}
	r.broadcast()
}

// Command is a message from a player. Only the fields its type needs are set.
type Command struct {
	Type string `json:"type"`
	Name string `json:"name"`
	Word string `json:"word"`
	Pace Pace   `json:"pace"`
	// ID grows with each guess of a player. The client sends a guess again until
	// it is acknowledged, so the same one may come twice.
	ID int64 `json:"id"`
}

// Handle runs a command of p. Commands that p may not give now are ignored:
// the client does not offer them, so they come from a race or a cheat.
func (r *Room) Handle(p *Player, c Command) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.run(p, c) {
		r.broadcast()
	}
}

func (r *Room) run(p *Player, c Command) (changed bool) {
	if !slices.Contains(r.players, p) {
		return false
	}
	switch c.Type {
	case "leave":
		r.remove(p)
		return true
	case "rename":
		name := cleanName(c.Name)
		if name == "" {
			return false
		}
		p.name = name
		return true
	case "setPace":
		if _, ok := paces[c.Pace]; !ok || p != r.host || r.phase != Lobby {
			return false
		}
		r.pace = c.Pace
		return true
	case "start": // from the lobby, or right after a game
		if p != r.host || r.phase == Playing {
			return false
		}
		r.start()
		return true
	case "guess":
		if r.phase != Playing {
			return false
		}
		if c.ID != 0 {
			if c.ID <= p.acked {
				return true // already counted: only acknowledge it again
			}
			p.acked = c.ID
		}
		r.guess(p, c.Word)
		return true
	case "giveUp":
		if p != r.host || r.phase != Playing {
			return false
		}
		r.end(nil)
		return true
	case "toLobby":
		if p != r.host || r.phase != Ended {
			return false
		}
		r.phase, r.puzzle, r.result = Lobby, nil, nil
		return true
	}
	return false
}

func (r *Room) start() {
	r.puzzle = r.model.NewPuzzle(r.pickSecret())
	r.phase, r.result, r.started = Playing, nil, r.now()
	for _, p := range r.players {
		p.tries, p.words, p.last = nil, nil, nil
	}
	r.shared, r.given, r.news = nil, 0, nil
	r.giveHints()
}

// pickSecret never gives the same word twice, until all have been played.
func (r *Room) pickSecret() string {
	if len(r.used) >= len(r.model.Secrets) {
		clear(r.used)
	}
	for {
		s := r.model.Secrets[mathrand.IntN(len(r.model.Secrets))]
		if !r.used[s] {
			r.used[s] = true
			return s
		}
	}
}

func (r *Room) guess(p *Player, typed string) {
	if len(p.tries) >= maxTries {
		return
	}
	score, ok := r.puzzle.Try(typed)
	if score.Word == "" {
		return
	}
	seq := 1
	if p.last != nil {
		seq = p.last.Seq + 1
	}
	if !ok {
		p.last = &attempt{Seq: seq, Status: "unknown", Word: score.Word}
		return
	}
	p.last = &attempt{Seq: seq, Status: "scored", Word: score.Word}
	if slices.ContainsFunc(p.tries, func(t try) bool { return t.Word == score.Word }) {
		p.last.Status = "repeated"
		return
	}
	t := try{Score: score, N: len(p.tries) + 1}
	leader, rank := r.leader(), 0
	if len(p.tries) > 0 {
		rank = p.tries[0].Rank
	}
	i, _ := slices.BinarySearchFunc(p.tries, t, func(a, b try) int { return a.compare(b) })
	p.tries = slices.Insert(p.tries, i, t)
	if score.Rank == game.Found {
		p.wins++
		r.end(p)
		return
	}
	r.report(p, leader, rank)
}

func (r *Room) end(winner *Player) {
	r.stopTimer()
	r.phase = Ended
	r.result = r.newResult(winner)
}

func (r *Room) remove(p *Player) {
	r.players = slices.DeleteFunc(r.players, func(q *Player) bool { return q == p })
	if p.conn != nil {
		p.conn.Close()
		p.conn = nil
	}
	if r.connected() == 0 && r.idle.IsZero() {
		r.idle = r.now()
	}
	if p == r.host {
		r.host = r.stand()
	}
}

// stand returns a player to take over as host, connected if possible.
func (r *Room) stand() *Player {
	for _, p := range r.players {
		if p.conn != nil {
			return p
		}
	}
	if len(r.players) > 0 {
		return r.players[0]
	}
	return nil
}

// sweep drops players who have been gone for too long. It returns false when
// the room itself is abandoned.
func (r *Room) sweep() (alive bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now, changed := r.now(), false
	if r.connected() == 0 {
		if now.Sub(r.idle) < abandon {
			return true // keep all seats: everybody may be coming back
		}
		r.stopTimer()
		return false
	}
	for _, p := range slices.Clone(r.players) {
		if p.conn != nil {
			continue
		}
		away := now.Sub(p.gone)
		if away >= absence && r.phase != Playing {
			r.remove(p)
			changed = true
		} else if away >= hostAbsence && p == r.host {
			r.host, changed = r.stand(), true
		}
	}
	if changed {
		r.broadcast()
	}
	return true
}

func (r *Room) connected() (n int) {
	for _, p := range r.players {
		if p.conn != nil {
			n++
		}
	}
	return n
}

func (r *Room) freeColor() int {
	for c := range maxPlayers {
		if !slices.ContainsFunc(r.players, func(p *Player) bool { return p.color == c }) {
			return c
		}
	}
	return 0
}

var defaultNames = []string{
	"Virgule", "Syllabe", "Voyelle", "Consonne", "Adverbe", "Accent",
	"Cédille", "Tréma", "Pronom", "Apostrophe", "Majuscule", "Synonyme",
}

func (r *Room) freeName() string {
	for _, i := range mathrand.Perm(len(defaultNames)) {
		if !slices.ContainsFunc(r.players, func(p *Player) bool { return p.name == defaultNames[i] }) {
			return defaultNames[i]
		}
	}
	return defaultNames[0]
}

func cleanName(s string) string {
	runes := []rune(strings.Join(strings.Fields(strings.ToValidUTF8(s, "")), " "))
	return strings.TrimSpace(string(runes[:min(len(runes), maxName)]))
}

func randomHex(bytes int) string {
	b := make([]byte, bytes)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func randomCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		panic(err)
	}
	return n.Add(n, big.NewInt(1000)).String()
}

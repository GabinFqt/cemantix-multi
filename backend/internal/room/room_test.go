package room

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"cemantix/internal/game"
)

var model = sync.OnceValue(func() *game.Model {
	m, err := game.Load()
	if err != nil {
		panic(err)
	}
	return m
})

type fakeConn struct {
	mu     sync.Mutex
	last   string
	closed bool
}

func (c *fakeConn) Send(m []byte) { c.mu.Lock(); c.last = string(m); c.mu.Unlock() }
func (c *fakeConn) Close()        { c.mu.Lock(); c.closed = true; c.mu.Unlock() }
func (c *fakeConn) state(t *testing.T) (v view) {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := json.Unmarshal([]byte(c.last), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

type table struct {
	hub    *Hub
	room   *Room
	time   time.Time
	tokens []string
	seats  []*Player
	conns  []*fakeConn
}

// sit opens a room with n connected players. The first one is the host.
func sit(t *testing.T, n int) *table {
	t.Helper()
	tb := &table{hub: NewHub(model()), time: time.Now()}
	tb.hub.now = func() time.Time { return tb.time }
	var err error
	if tb.room, err = tb.hub.Create(); err != nil {
		t.Fatal(err)
	}
	for range n {
		token, err := tb.room.Join("")
		if err != nil {
			t.Fatal(err)
		}
		conn := &fakeConn{}
		p, _ := tb.room.Connect(token, conn)
		tb.tokens, tb.seats, tb.conns = append(tb.tokens, token), append(tb.seats, p), append(tb.conns, conn)
	}
	return tb
}

func (tb *table) do(i int, c Command)   { tb.room.Handle(tb.seats[i], c) }
func (tb *table) guess(i int, w string) { tb.do(i, Command{Type: "guess", Word: w}) }
func (tb *table) secret(w string)       { tb.room.puzzle = tb.room.model.NewPuzzle(w) }
func (tb *table) start()                { tb.do(0, Command{Type: "start"}) }
func (tb *table) lose(i int)            { tb.room.Disconnect(tb.seats[i], tb.conns[i]) }
func (tb *table) wait(d time.Duration)  { tb.time = tb.time.Add(d); tb.hub.sweep() }

func TestFirstToFindWins(t *testing.T) {
	tb := sit(t, 3)
	tb.start()
	tb.secret("chat")
	tb.guess(1, "chien")
	tb.time = tb.time.Add(90 * time.Second)
	tb.guess(1, "chat")
	tb.guess(2, "chat") // too late
	for i, c := range tb.conns {
		v := c.state(t)
		r := v.Result
		if v.Phase != Ended || r == nil || r.Winner != tb.seats[1].ID || r.Secret != "chat" || r.Tries != 2 || r.Seconds != 90 {
			t.Fatalf("player %d sees %+v %+v", i, v, r)
		}
		if v.Players[1].Wins != 1 || v.Players[2].Wins != 0 {
			t.Errorf("wins: %+v", v.Players)
		}
		if len(r.Boards) != 1 || r.Boards[0].Best[0].Word != "chien" {
			t.Errorf("boards: %+v", r.Boards)
		}
	}
	tb.start()
	if v := tb.conns[1].state(t); v.Phase != Playing || v.Players[1].Wins != 1 || len(v.Tries) != 0 || v.Result != nil {
		t.Errorf("the next game must start clean: %+v", v)
	}
}

func TestWordsStayPrivateDuringTheGame(t *testing.T) {
	tb := sit(t, 2)
	tb.start()
	tb.secret("pluie")
	tb.guess(0, "orage")
	v := tb.conns[1].state(t)
	if v.Players[0].Best == nil || v.Players[0].Best.Rank == 0 || v.Players[0].Tries != 1 {
		t.Errorf("the others must see the progress: %+v", v.Players[0])
	}
	for _, word := range []string{"orage", "pluie"} {
		if strings.Contains(tb.conns[1].last, word) {
			t.Errorf("%q leaked: %s", word, tb.conns[1].last)
		}
	}
	if strings.Contains(tb.conns[0].last, "pluie") {
		t.Error("the secret leaked")
	}
}

func TestGuesses(t *testing.T) {
	tb := sit(t, 1)
	tb.start()
	tb.secret("chat")
	last := func() attempt { return *tb.conns[0].state(t).Last }
	tb.guess(0, "voiture")
	tb.guess(0, "Chien ")
	tb.guess(0, "maison")
	v := tb.conns[0].state(t)
	if len(v.Tries) != 3 || v.Tries[0].Word != "chien" || v.Tries[0].N != 2 {
		t.Errorf("tries must be sorted: %+v", v.Tries)
	}
	tb.guess(0, "chien")
	if l := last(); l.Status != "repeated" || l.Seq != 4 {
		t.Errorf("repeated word: %+v", l)
	}
	tb.guess(0, "blurgh")
	if l := last(); l.Status != "unknown" || l.Word != "blurgh" {
		t.Errorf("unknown word: %+v", l)
	}
	if n := len(tb.conns[0].state(t).Tries); n != 3 {
		t.Errorf("%d tries, only the scored ones count", n)
	}
}

func TestOnlyTheHostRunsTheGame(t *testing.T) {
	tb := sit(t, 2)
	tb.do(1, Command{Type: "start"})
	if tb.room.phase != Lobby {
		t.Fatal("a guest started the game")
	}
	tb.guess(0, "chat") // no game: must not crash
	tb.start()
	tb.do(1, Command{Type: "giveUp"})
	if tb.room.phase != Playing {
		t.Fatal("a guest gave up for everybody")
	}
	tb.do(0, Command{Type: "giveUp"})
	if r := tb.conns[1].state(t).Result; r == nil || r.Winner != "" || r.Secret == "" {
		t.Errorf("giving up must reveal the word: %+v", r)
	}
	tb.do(0, Command{Type: "toLobby"})
	if tb.room.phase != Lobby {
		t.Error("back to the lobby")
	}
}

func TestSeatsSurviveDisconnections(t *testing.T) {
	tb := sit(t, 3)
	tb.start()
	tb.secret("chat")
	tb.guess(0, "chien")
	tb.lose(0)
	tb.wait(time.Hour)
	if tb.room.host != tb.seats[1] || len(tb.room.players) != 3 {
		t.Fatal("the host must be replaced, and keep their seat during the game")
	}
	conn := &fakeConn{}
	if _, ok := tb.room.Connect(tb.tokens[0], conn); !ok || len(conn.state(t).Tries) != 1 {
		t.Fatal("guesses must be there after coming back")
	}
	tb.guess(1, "chat")
	tb.lose(2)
	tb.wait(absence - time.Second)
	if len(tb.room.players) != 3 {
		t.Error("dropped too early")
	}
	tb.wait(time.Second)
	if len(tb.room.players) != 2 {
		t.Error("absent players must be dropped between games")
	}
}

func TestLateArrivalPlays(t *testing.T) {
	tb := sit(t, 1)
	tb.start()
	tb.secret("chat")
	token, _ := tb.room.Join("  Mamie   Jo  ")
	conn := &fakeConn{}
	p, _ := tb.room.Connect(token, conn)
	tb.room.Handle(p, Command{Type: "guess", Word: "chat"})
	if v := conn.state(t); v.Result == nil || v.Result.Name != "Mamie Jo" {
		t.Errorf("%+v", v)
	}
}

func TestLeavingAndAbandon(t *testing.T) {
	tb := sit(t, 2)
	tb.do(0, Command{Type: "leave"})
	if tb.room.host != tb.seats[1] || !tb.conns[0].closed {
		t.Error("leaving must hand the room over")
	}
	tb.do(0, Command{Type: "start"}) // no longer in the room
	if tb.room.phase != Lobby {
		t.Error("a player who left still has powers")
	}
	tb.lose(1)
	tb.wait(abandon - time.Second)
	if tb.hub.Find(tb.room.Code) == nil {
		t.Error("closed too early")
	}
	tb.wait(time.Second)
	if tb.hub.Find(tb.room.Code) != nil {
		t.Error("abandoned rooms must be closed")
	}
}

func TestSecretsDoNotRepeat(t *testing.T) {
	r := newRoom("1234", model(), time.Now)
	seen := map[string]bool{}
	for range r.model.Secrets {
		s := r.pickSecret()
		if seen[s] {
			t.Fatalf("%q came twice", s)
		}
		seen[s] = true
	}
	r.pickSecret() // must start over, not hang
}

func TestAGuessSentAgainCountsOnce(t *testing.T) {
	tb := sit(t, 2)
	tb.start()
	tb.secret("chat")
	tb.do(0, Command{Type: "guess", Word: "chien", ID: 10})
	tb.do(0, Command{Type: "guess", Word: "chien", ID: 10})
	v := tb.conns[0].state(t)
	if v.Acked != 10 || len(v.Tries) != 1 || v.Last.Status != "scored" {
		t.Errorf("the second copy must be silent: %+v %+v", v, v.Last)
	}
	if other := tb.conns[1].state(t); other.Acked != 0 {
		t.Error("an acknowledgement is only for its player")
	}
	tb.do(0, Command{Type: "guess", Word: "blurgh", ID: 11})
	if v := tb.conns[0].state(t); v.Acked != 11 {
		t.Error("unknown words must be acknowledged too, or they come back forever")
	}
}

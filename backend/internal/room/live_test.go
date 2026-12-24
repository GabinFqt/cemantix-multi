package room

import (
	"strings"
	"testing"
	"time"
)

// pass lets time go by, then does what the timer would have done.
func (tb *table) pass(d time.Duration) {
	tb.time = tb.time.Add(d)
	tb.room.mu.Lock()
	defer tb.room.mu.Unlock()
	if tb.room.giveHints() {
		tb.room.broadcast()
	}
}

func TestHintsComeWithTimeForEverybody(t *testing.T) {
	tb := sit(t, 2)
	tb.start()
	if v := tb.conns[1].state(t); len(v.Hints) != 0 || v.HintMs != (3*time.Minute).Milliseconds() {
		t.Fatalf("at the start: %+v", v)
	}
	tb.pass(3*time.Minute - time.Second)
	if v := tb.conns[1].state(t); len(v.Hints) != 0 {
		t.Fatal("too early")
	}
	for i, kind := range []string{"word", "word", "length", "riddle"} {
		tb.pass(3 * time.Minute)
		for _, c := range tb.conns {
			v := c.state(t)
			// Nobody has tried anything: they are all as lost, so all get the same.
			if n := v.News[len(v.News)-1]; len(v.Hints) != i+1 || v.Hints[i].Kind != kind || n.Kind != "hint" || n.To != nil {
				t.Fatalf("hint %d: %+v, news %+v", i, v.Hints, v.News)
			}
			if (v.HintMs > 0) != (i < 3) {
				t.Errorf("after hint %d, next in %d ms", i, v.HintMs)
			}
		}
	}
	tb.pass(time.Hour) // nothing left: must not crash
	tb.guess(0, tb.room.puzzle.Secret)
	if r := tb.conns[1].state(t).Result; r.Hints != 4 {
		t.Errorf("the result must count the hints of the winner: %+v", r)
	}
	tb.start()
	if v := tb.conns[1].state(t); len(v.Hints) != 0 || len(v.News) != 0 {
		t.Errorf("the next game must start without hints: %+v", v)
	}
}

func TestWordsHelpThoseBehind(t *testing.T) {
	tb := sit(t, 3)
	tb.start()
	tb.secret("chat")
	tb.guess(0, "chien") // far ahead
	tb.guess(1, "canapé")
	lead, low := tb.seats[0].best(), tb.seats[1].best()
	previous := []int{0, low, 0}
	for range wordHints {
		tb.pass(3 * time.Minute)
		if v := tb.conns[0].state(t); len(v.Hints) != 0 || len(v.News[len(v.News)-1].To) != 2 {
			t.Fatalf("the leader needs no word: %+v, %+v", v.Hints, v.News)
		}
		for i := 1; i < 3; i++ {
			v := tb.conns[i].state(t)
			got := v.Hints[len(v.Hints)-1].Score
			if got.Rank <= previous[i] || got.Rank >= lead {
				t.Errorf("player %d, between %d and %d: %+v", i, previous[i], lead, got)
			}
			if strings.Contains(tb.conns[0].last, `"`+got.Word+`"`) {
				t.Errorf("the leader sees %q", got.Word)
			}
			previous[i] = got.Rank
		}
	}
	token, _ := tb.room.Join("")
	late := &fakeConn{}
	tb.room.Connect(token, late)
	tb.pass(3 * time.Minute)
	if v := late.state(t); len(v.Hints) != 1 || v.Hints[0].Kind != "length" {
		t.Errorf("a late player gets what is for everybody: %+v", v.Hints)
	}
}

func TestWordsWhenNobodyIsBehind(t *testing.T) {
	tb := sit(t, 2)
	tb.start()
	tb.secret("chat")
	tb.guess(0, "canapé") // in the top 1000, but still lost
	tb.pass(3 * time.Minute)
	a, b := tb.conns[0].state(t).Hints, tb.conns[1].state(t).Hints
	if len(a) != 1 || len(b) != 1 || a[0].Score.Word != b[0].Score.Word || a[0].Score.Rank < lukewarm-spread {
		t.Fatalf("both must get the same word: %+v, %+v", a, b)
	}
	tb.guess(0, a[0].Score.Word)
	tb.guess(1, a[0].Score.Word)
	tb.pass(3 * time.Minute)
	c, d := tb.conns[0].state(t).Hints, tb.conns[1].state(t).Hints
	if len(c) != 2 || len(d) != 2 || c[1].Score.Word != d[1].Score.Word || c[1].Score.Rank <= a[0].Score.Rank {
		t.Errorf("neck and neck, a better word for both: %+v, %+v", c, d)
	}

	alone := sit(t, 1)
	alone.start()
	alone.secret("chat")
	alone.guess(0, "chien")
	alone.pass(3 * time.Minute)
	if v := alone.conns[0].state(t); len(v.Hints) != 0 || v.News[len(v.News)-1].Kind != "noHint" {
		t.Errorf("so close, a word would not help: %+v, %+v", v.Hints, v.News)
	}
}

func TestTheHostChoosesThePace(t *testing.T) {
	tb := sit(t, 2)
	tb.do(1, Command{Type: "setPace", Pace: Fast})
	tb.do(0, Command{Type: "setPace", Pace: "crazy"})
	if tb.room.pace != Normal {
		t.Fatalf("pace is %q", tb.room.pace)
	}
	tb.do(0, Command{Type: "setPace", Pace: Fast})
	tb.start()
	tb.pass(90 * time.Second)
	if v := tb.conns[1].state(t); len(v.Hints) != 1 || v.Pace != Fast {
		t.Errorf("fast: %+v", v)
	}
	tb.do(0, Command{Type: "giveUp"})
	tb.do(0, Command{Type: "toLobby"})
	tb.do(0, Command{Type: "setPace", Pace: NoHints})
	tb.start()
	tb.pass(time.Hour)
	if v := tb.conns[1].state(t); len(v.Hints) != 0 || v.HintMs != 0 {
		t.Errorf("no hints: %+v", v)
	}
}

func TestTheTimerGivesHintsByItself(t *testing.T) {
	paces["test"] = 20 * time.Millisecond
	defer delete(paces, "test")
	r, err := NewHub(model()).Create()
	if err != nil {
		t.Fatal(err)
	}
	token, _ := r.Join("")
	conn := &fakeConn{}
	p, _ := r.Connect(token, conn)
	r.Handle(p, Command{Type: "setPace", Pace: "test"})
	r.Handle(p, Command{Type: "start"})
	for end := time.Now().Add(3 * time.Second); len(conn.state(t).Hints) < 4; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no hints")
		}
	}
}

func TestNews(t *testing.T) {
	tb := sit(t, 2)
	tb.start()
	tb.secret("chat")
	last := func() news {
		v := tb.conns[0].state(t)
		if len(v.News) == 0 {
			return news{}
		}
		return v.News[len(v.News)-1]
	}
	tb.guess(0, "maison")
	if n := last(); n.Kind != "" {
		t.Errorf("a cold word is no news: %+v", n)
	}
	tb.guess(0, "canapé") // the edge of the top 1000
	tb.guess(1, "animal")
	if n := last(); n.Player != tb.seats[1].ID || n.Kind != "burning" || n.Rank < burning {
		t.Errorf("burning: %+v", n)
	}
	seq := last().Seq
	tb.guess(1, "voiture")
	if last().Seq != seq {
		t.Errorf("no progress, no news: %+v", last())
	}
	tb.guess(0, "chien")
	tb.guess(1, "matou")
	tb.guess(0, "minou")
	tb.guess(1, "chats")
	if n := last(); n.Kind != "lead" || n.Player != tb.seats[1].ID || n.Seq <= seq {
		t.Errorf("lead: %+v", n)
	}
	for _, word := range []string{"animal", "matou", "chats", "chat\""} {
		if strings.Contains(tb.conns[0].last, word) {
			t.Errorf("the news leaked %q", word)
		}
	}
}

func TestAwards(t *testing.T) {
	tb := sit(t, 3)
	tb.start()
	tb.secret("chat")
	for _, w := range []string{"voiture", "maison", "robinet", "école", "chien"} {
		tb.guess(0, w)
	}
	tb.guess(1, "table")
	tb.guess(1, "chat")
	got := map[string]award{}
	for _, a := range tb.conns[2].state(t).Result.Awards {
		got[a.Kind] = a
	}
	if a := got["tries"]; a.Player != tb.seats[0].ID || a.Value != 5 {
		t.Errorf("tries: %+v", a)
	}
	if a := got["comeback"]; a.Word != "chien" || a.Value < 900 {
		t.Errorf("the winning word must not count: %+v", a)
	}
	if a := got["furthest"]; a.Word == "" || a.Temp > 10 {
		t.Errorf("furthest: %+v", a)
	}

	alone := sit(t, 1)
	alone.start()
	alone.guess(0, "maison")
	alone.do(0, Command{Type: "giveUp"})
	if a := alone.conns[0].state(t).Result.Awards; len(a) != 0 {
		t.Errorf("no awards alone: %+v", a)
	}
}

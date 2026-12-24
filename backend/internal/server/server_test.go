package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gorilla/websocket"

	"cemantix/internal/game"
	"cemantix/internal/room"
)

func start(t *testing.T) string { return startWith(t, defaultTiming) }

func startWith(t *testing.T, timing timing) string {
	t.Helper()
	static, err := Static(fstest.MapFS{
		"index.html":      {Data: []byte("<!doctype html>" + strings.Repeat("cemantix ", 100))},
		"assets/app-1.js": {Data: []byte("1")},
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := game.Load()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newHandler(room.NewHub(model), static, timing))
	t.Cleanup(srv.Close)
	return srv.URL
}

func post(t *testing.T, url string) (status int, body map[string]string) {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(`{"name":"Léa"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, body
}

type client struct {
	t  *testing.T
	ws *websocket.Conn
}

func dial(t *testing.T, url, code, token string) client {
	t.Helper()
	ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(url, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ws.Close() })
	c := client{t, ws}
	c.send(map[string]any{"code": code, "token": token})
	return c
}

func (c client) send(v any) {
	c.t.Helper()
	if err := c.ws.WriteJSON(v); err != nil {
		c.t.Fatal(err)
	}
}

// until reads messages until one satisfies ok.
func (c client) until(ok func(m map[string]any) bool) map[string]any {
	c.t.Helper()
	_ = c.ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		var m map[string]any
		if err := c.ws.ReadJSON(&m); err != nil {
			c.t.Fatal(err)
		}
		if ok(m) {
			return m
		}
	}
}

func TestAGameOverTheNetwork(t *testing.T) {
	url := start(t)
	_, host := post(t, url+"/api/rooms")
	_, guest := post(t, url+"/api/rooms/"+host["code"]+"/players")
	a, b := dial(t, url, host["code"], host["token"]), dial(t, url, host["code"], guest["token"])
	b.until(func(m map[string]any) bool { return len(m["players"].([]any)) == 2 })
	if err := a.ws.WriteMessage(websocket.TextMessage, []byte(`{"type":`)); err != nil { // must be survived
		t.Fatal(err)
	}
	a.send(map[string]any{"type": "start"})
	b.until(func(m map[string]any) bool { return m["phase"] == "playing" })
	b.send(map[string]any{"type": "guess", "word": "maison"})
	b.until(func(m map[string]any) bool { return m["tries"] != nil })
	a.until(func(m map[string]any) bool {
		return m["tries"] == nil && m["players"].([]any)[1].(map[string]any)["tries"] == 1.0
	})
	a.send(map[string]any{"type": "giveUp"})
	m := b.until(func(m map[string]any) bool { return m["phase"] == "ended" })
	if m["result"].(map[string]any)["secret"] == "" {
		t.Error("the word must be revealed")
	}
}

func TestStrangersAreTurnedAway(t *testing.T) {
	url := start(t)
	if status, body := post(t, url+"/api/rooms/0000/players"); status != http.StatusNotFound || body["error"] != "notFound" {
		t.Errorf("unknown room: %d %v", status, body)
	}
	_, host := post(t, url+"/api/rooms")
	for _, token := range []string{"", "wrong"} {
		dial(t, url, host["code"], token).until(func(m map[string]any) bool { return m["type"] == "gone" })
	}
	for range 11 {
		post(t, url+"/api/rooms/"+host["code"]+"/players")
	}
	if status, body := post(t, url+"/api/rooms/"+host["code"]+"/players"); status != http.StatusConflict || body["error"] != "full" {
		t.Errorf("full room: %d %v", status, body)
	}
	header := http.Header{"Origin": {"https://elsewhere.example"}}
	if _, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(url, "http")+"/ws", header); err == nil {
		t.Error("another site opened a socket")
	}
}

func TestStaticFiles(t *testing.T) {
	url := start(t)
	for path, cache := range map[string]string{"/": "no-cache", "/assets/app-1.js": "public, max-age=31536000, immutable"} {
		res, err := http.Get(url + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 || res.Header.Get("Cache-Control") != cache {
			t.Errorf("%s: %d, cache %q", path, res.StatusCode, res.Header.Get("Cache-Control"))
		}
	}
	if res, err := http.Get(url + "/nope"); err != nil || res.StatusCode != http.StatusNotFound {
		t.Error("unknown files must give a 404")
	}
}

func TestTheServerKeepsBeating(t *testing.T) {
	url := startWith(t, timing{beat: 20 * time.Millisecond, pongLimit: time.Second})
	_, host := post(t, url+"/api/rooms")
	c := dial(t, url, host["code"], host["token"])
	for range 3 {
		c.until(func(m map[string]any) bool { return m["type"] == "beat" })
	}
}

// A phone whose wifi died says nothing, not even goodbye.
func TestASilentPlayerIsShownAbsent(t *testing.T) {
	url := startWith(t, timing{beat: 50 * time.Millisecond, pongLimit: 300 * time.Millisecond})
	_, host := post(t, url+"/api/rooms")
	_, guest := post(t, url+"/api/rooms/"+host["code"]+"/players")
	a := dial(t, url, host["code"], host["token"])
	online := func(want bool) func(m map[string]any) bool {
		return func(m map[string]any) bool {
			players, ok := m["players"].([]any)
			return ok && players[1].(map[string]any)["online"] == want
		}
	}
	dial(t, url, host["code"], guest["token"]) // never reads, so never answers pings
	a.until(online(true))
	a.until(online(false))
	again := dial(t, url, host["code"], guest["token"])
	again.until(online(true)) // the seat is still there
}

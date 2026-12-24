// Package server exposes rooms over HTTP and WebSocket, and serves the client.
package server

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"cemantix/internal/room"
)

const (
	maxMessage   = 4 << 10
	authTimeout  = 10 * time.Second
	writeTimeout = 10 * time.Second
)

// Wifi can go silent without closing anything. Both sides watch for that: the
// client expects a beat (browsers hide pings from pages), the server a pong.
type timing struct{ beat, pongLimit time.Duration }

// The client gives up after 8 seconds without a beat: see connection.ts.
var defaultTiming = timing{beat: 3 * time.Second, pongLimit: 15 * time.Second}

// New returns the handler of the whole site. Files in static are served at /.
func New(hub *room.Hub, static http.Handler) http.Handler {
	return newHandler(hub, static, defaultTiming)
}

func newHandler(hub *room.Hub, static http.Handler, t timing) http.Handler {
	s := &server{hub: hub, timing: t}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", s.create)
	mux.HandleFunc("POST /api/rooms/{code}/players", s.join)
	mux.HandleFunc("GET /api/lan", lan)
	mux.HandleFunc("GET /ws", s.socket)
	mux.Handle("/", static)
	return mux
}

type server struct {
	hub    *room.Hub
	timing timing
	// The zero upgrader only accepts pages of the same origin.
	upgrader websocket.Upgrader
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	rm, err := s.hub.Create()
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "busy")
		return
	}
	s.seat(w, r, rm)
}

func (s *server) join(w http.ResponseWriter, r *http.Request) {
	rm := s.hub.Find(r.PathValue("code"))
	if rm == nil {
		fail(w, http.StatusNotFound, "notFound")
		return
	}
	s.seat(w, r, rm)
}

func (s *server) seat(w http.ResponseWriter, r *http.Request, rm *room.Room) {
	var body struct{ Name string }
	// The name is optional: a missing or broken body gets a default one.
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMessage)).Decode(&body)
	token, err := rm.Join(body.Name)
	if errors.Is(err, room.ErrFull) {
		fail(w, http.StatusConflict, "full")
		return
	}
	reply(w, http.StatusOK, map[string]string{"code": rm.Code, "token": token})
}

// lan tells the address of this machine on the local network. A page opened on
// localhost needs it: an invitation to "localhost" is useless on a phone.
func lan(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, map[string]string{"host": LANAddress()})
}

// LANAddress returns the first private IPv4 address of this machine, or "".
func LANAddress() string {
	interfaces, _ := net.Interfaces()
	for _, i := range interfaces {
		// Tunnels (VPN) are point to point: phones cannot reach them.
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addresses, _ := i.Addrs()
		for _, a := range addresses {
			if ip, ok := a.(*net.IPNet); ok && ip.IP.To4() != nil && ip.IP.IsPrivate() {
				return ip.IP.String()
			}
		}
	}
	return ""
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, reason string) {
	reply(w, status, map[string]string{"error": reason})
}

func (s *server) socket(w http.ResponseWriter, r *http.Request) {
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has already replied
	}
	defer ws.Close()
	ws.SetReadLimit(maxMessage)

	// The token travels in the first message, not in the URL, to stay out of
	// the access logs.
	var auth struct{ Code, Token string }
	_ = ws.SetReadDeadline(time.Now().Add(authTimeout))
	if ws.ReadJSON(&auth) != nil {
		return
	}
	c := newConn(ws)
	go c.write(s.timing.beat)
	defer c.shut()

	var player *room.Player
	rm, ok := s.hub.Find(auth.Code), false
	if rm != nil {
		player, ok = rm.Connect(auth.Token, c)
	}
	if !ok {
		c.Send([]byte(`{"type":"gone"}`))
		c.Close()
		<-c.written
		return
	}
	defer rm.Disconnect(player, c)

	alive := func(string) error { return ws.SetReadDeadline(time.Now().Add(s.timing.pongLimit)) }
	ws.SetPongHandler(alive)
	_ = alive("")
	for {
		_, message, err := ws.ReadMessage()
		if err != nil {
			var timeout net.Error
			if errors.As(err, &timeout) && timeout.Timeout() {
				log.Printf("room %s: %s no longer answers, check the wifi", auth.Code, r.RemoteAddr)
			}
			return
		}
		var cmd room.Command
		if json.Unmarshal(message, &cmd) != nil {
			continue
		}
		rm.Handle(player, cmd)
	}
}

// conn is a room.Conn over a WebSocket. Rooms send whole states, so when the
// network is slow only the latest one matters: it replaces the one waiting.
type conn struct {
	ws      *websocket.Conn
	mu      sync.Mutex
	next    []byte
	wake    chan struct{}
	closing chan struct{} // send what is waiting, then close
	once    sync.Once
	dead    chan struct{} // the reader is gone
	written chan struct{} // the writer is gone
}

func newConn(ws *websocket.Conn) *conn {
	return &conn{ws: ws, wake: make(chan struct{}, 1), closing: make(chan struct{}), dead: make(chan struct{}), written: make(chan struct{})}
}

func (c *conn) Send(message []byte) {
	c.mu.Lock()
	c.next = message
	c.mu.Unlock()
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *conn) Close() { c.once.Do(func() { close(c.closing) }) }

func (c *conn) shut() { close(c.dead) }

func (c *conn) write(every time.Duration) {
	beat := time.NewTicker(every)
	defer func() {
		beat.Stop()
		c.ws.Close() // also wakes the reader up
		close(c.written)
	}()
	for {
		var err error
		select {
		case <-c.dead:
			return
		case <-c.wake:
			err = c.flush()
		case <-beat.C:
			_ = c.ws.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err = c.ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"beat"}`)); err == nil {
				err = c.ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeTimeout))
			}
		case <-c.closing:
			if err = c.flush(); err == nil {
				bye := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
				_ = c.ws.WriteControl(websocket.CloseMessage, bye, time.Now().Add(writeTimeout))
			}
			return
		}
		if err != nil {
			log.Printf("websocket: %v", err)
			return
		}
	}
}

func (c *conn) flush() error {
	c.mu.Lock()
	message := c.next
	c.next = nil
	c.mu.Unlock()
	if message == nil {
		return nil
	}
	_ = c.ws.SetWriteDeadline(time.Now().Add(writeTimeout))
	return c.ws.WriteMessage(websocket.TextMessage, message)
}

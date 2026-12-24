package room

import (
	"errors"
	"sync"
	"time"

	"cemantix/internal/game"
)

const maxRooms = 2000

var ErrBusy = errors.New("too many rooms")

// Hub keeps the rooms, by code.
type Hub struct {
	mu    sync.Mutex
	rooms map[string]*Room
	model *game.Model
	now   func() time.Time
}

// NewHub returns an empty hub whose games use the words of model.
func NewHub(model *game.Model) *Hub {
	return &Hub{rooms: map[string]*Room{}, model: model, now: time.Now}
}

// Create opens a room under a free code.
func (h *Hub) Create() (*Room, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.rooms) >= maxRooms {
		return nil, ErrBusy
	}
	for {
		code := randomCode()
		if _, taken := h.rooms[code]; !taken {
			h.rooms[code] = newRoom(code, h.model, h.now)
			return h.rooms[code], nil
		}
	}
}

// Find returns the room with that code, or nil.
func (h *Hub) Find(code string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.rooms[code]
}

// Run sweeps absent players and abandoned rooms until stop is closed.
func (h *Hub) Run(stop <-chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			h.sweep()
		}
	}
}

func (h *Hub) sweep() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for code, r := range h.rooms {
		if !r.sweep() {
			delete(h.rooms, code)
		}
	}
}

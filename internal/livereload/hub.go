package livereload

import (
	"strconv"
	"sync"
	"time"
)

// Hub fans out broadcast messages to all connected SSE clients.
//
// It also tracks a version that changes on every broadcast and differs
// between server runs. Clients receive it on connect, so a tab that dropped
// its connection (e.g. while hidden) can tell on reconnect whether it missed
// a reload.
type Hub struct {
	clients map[chan string]struct{}
	mu      sync.Mutex
	runID   string
	count   uint64
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[chan string]struct{}),
		runID:   strconv.FormatInt(time.Now().UnixNano(), 36),
	}
}

// addClient registers ch and returns the current version. Both happen under
// one lock, so any broadcast after the returned version is delivered to ch.
func (h *Hub) addClient(ch chan string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[ch] = struct{}{}
	return h.versionLocked()
}

func (h *Hub) removeClient(ch chan string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, ch)
}

func (h *Hub) versionLocked() string {
	return h.runID + "-" + strconv.FormatUint(h.count, 10)
}

// Broadcast sends a message to all connected SSE clients and advances the
// version.
func (h *Hub) Broadcast(message string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.count++
	for ch := range h.clients {
		select {
		case ch <- message:
		default:
			// client too slow; skip rather than block
		}
	}
}

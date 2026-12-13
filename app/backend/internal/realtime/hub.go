// Package realtime tells a signed-in user's open tabs that something changed (D124).
package realtime

import "sync"

// sendBuffer is how many events may wait for one client before it counts as too slow.
const sendBuffer = 16

type client struct {
	// send is closed by the hub to end the connection.
	send chan string
}

// Hub holds the open connections of each user. It works for one server instance only.
type Hub struct {
	mu      sync.Mutex
	clients map[int64]map[*client]struct{}
	closed  bool
	// running counts the connections that Close waits for.
	running sync.WaitGroup
}

func NewHub() *Hub {
	return &Hub{clients: make(map[int64]map[*client]struct{})}
}

// Notify queues the event for every connection of the user. It never blocks:
// a client whose queue is full is dropped.
func (h *Hub) Notify(userID int64, event string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients[userID] {
		select {
		case c.send <- event:
		default:
			h.drop(userID, c)
		}
	}
}

// Close ends every connection, refuses new ones and waits until they are gone.
func (h *Hub) Close() {
	h.mu.Lock()
	h.closed = true
	for userID, clients := range h.clients {
		for c := range clients {
			h.drop(userID, c)
		}
	}
	h.mu.Unlock()
	h.running.Wait()
}

// add returns nil when the hub is closed.
func (h *Hub) add(userID int64) *client {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	c := &client{send: make(chan string, sendBuffer)}
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*client]struct{})
	}
	h.clients[userID][c] = struct{}{}
	h.running.Add(1)
	return c
}

// remove is called once by each connection when it ends.
func (h *Hub) remove(userID int64, c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[userID][c]; ok {
		h.drop(userID, c)
	}
	h.running.Done()
}

// drop needs the lock and a client that is still in the map.
func (h *Hub) drop(userID int64, c *client) {
	delete(h.clients[userID], c)
	if len(h.clients[userID]) == 0 {
		delete(h.clients, userID)
	}
	close(c.send)
}

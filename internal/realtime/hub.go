package realtime

import "sync"

type client struct {
	send      chan []byte
	closeSlow func()
}

type Hub struct {
	mu      sync.RWMutex
	members map[int64]map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{members: make(map[int64]map[*client]struct{})}
}

func (h *Hub) Deliver(memberIDs []int64, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, memberID := range memberIDs {
		for c := range h.members[memberID] {
			select {
			case c.send <- payload:
			default:
				c.closeSlow()
			}
		}
	}
}

func (h *Hub) add(memberID int64, c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.members[memberID] == nil {
		h.members[memberID] = make(map[*client]struct{})
	}
	h.members[memberID][c] = struct{}{}
}

func (h *Hub) remove(memberID int64, c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.members[memberID], c)
	if len(h.members[memberID]) == 0 {
		delete(h.members, memberID)
	}
}

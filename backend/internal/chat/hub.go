package chat

import "sync"

type Hub struct {
	mu         sync.RWMutex
	clients    map[string]*Client // key: conversationID
	register   chan *Client
	unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		register:   make(chan *Client, 8),
		unregister: make(chan *Client, 8),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			// Close existing connection for this conversation if any
			if old, ok := h.clients[c.conversationID]; ok {
				close(old.send)
			}
			h.clients[c.conversationID] = c
			h.mu.Unlock()
		case c := <-h.unregister:
			h.mu.Lock()
			if cur, ok := h.clients[c.conversationID]; ok && cur == c {
				delete(h.clients, c.conversationID)
				close(c.send)
			}
			h.mu.Unlock()
		}
	}
}

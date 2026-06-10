package websocket

import (
	"net"
	"sync"

	"github.com/gobwas/ws/wsutil"
)

type Hub struct {
	mu      sync.Mutex
	clients map[net.Conn]bool
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[net.Conn]bool),
	}
}

func (h *Hub) AddClient(conn net.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[conn] = true
}

func (h *Hub) RemoveClient(conn net.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.clients, conn)
}

func (h *Hub) Broadcast(msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	for client := range h.clients {
		// not needed but can be used to avoid sending the message back to the sender
		// if we are already adding the message as html when sent
		// if client == sender {
		// 	continue
		// }

		err := wsutil.WriteServerText(client, msg)
		if err != nil {
			h.RemoveClient(client)
			client.Close()
		}
	}
}

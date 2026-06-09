package handler

import (
	"log"
	"net/http"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"

	wsHub "github.com/MishraShardendu22/scale-sockets-millions/internal/websocket"
)

var hub = wsHub.NewHub()

func WSHandler(w http.ResponseWriter, r *http.Request) {
	conn, _, _, err := ws.UpgradeHTTP(r, w)
	if err != nil {
		log.Println(err)
		return
	}

	hub.AddClient(conn)
	log.Println("Client connected")

	defer func() {
		hub.RemoveClient(conn)
		conn.Close()
		log.Println("Client disconnected")
	}()

	for {
		// op → websocket frame type
		// msg, op, err := wsutil.ReadClientData(conn)

		msg, _, err := wsutil.ReadClientData(conn)

		if err != nil {
			log.Println("Disconnected")
			break
		}

		log.Printf("Message: %s\n", msg)

		// Broadcast to all OTHER connected clients
		hub.Broadcast(conn, msg)
	}
}

// Production grade Web Socket handler
// go get github.com/gobwas/ws

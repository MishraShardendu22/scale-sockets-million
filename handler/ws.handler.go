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

	client := &wsHub.Client{
		Conn:     conn,
		Room:     "global",
		Username: "anonymous",
	}

	hub.AddClient(client)
	log.Println("Client connected")

	defer func() {
		// Previously:
		// hub.RemoveClient(conn)
		hub.RemoveClient(client)

		log.Println("Client disconnected")
	}()

	for {
		msg, _, err := wsutil.ReadClientData(client.Conn)
		if err != nil {
			log.Println("Disconnected")
			break
		}

		log.Printf("Message: %s\n", msg)

		// Previously:
		// hub.Broadcast(conn, msg)
		hub.Broadcast(client.Room, msg)
	}
}

// Production grade Web Socket handler
// go get github.com/gobwas/ws

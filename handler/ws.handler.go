package handler

import (
	"log"
	"net/http"

	"github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
)

func WSHandler(w http.ResponseWriter, r *http.Request) {
	conn, _, _, err := ws.UpgradeHTTP(r, w)
	if err != nil {
		log.Println(err)
		return
	}

	defer conn.Close()
	log.Println("Client connected")

	for {
		// ye basically reads the message from the client(browser)
		msg, op, err := wsutil.ReadClientData(conn)
		if err != nil {
			log.Println("Disconnected")
			break
		}

		log.Printf("Message: %s\n", msg)
		
		// and then writes the same message back to the client(browser)
		err = wsutil.WriteServerMessage(conn, op, msg)
		if err != nil {
			log.Println(err)
			break
		}
	}
}

// Production grade Web Socket handler
// go get github.com/gobwas/ws

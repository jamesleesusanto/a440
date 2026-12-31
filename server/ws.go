package main

import (
	"log"
	"net/http"

	"github.com/coder/websocket"
)

func handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Println("accept error:", err)
		return
	}
	defer conn.CloseNow()

	for {
		msgType, msg, err := conn.Read(r.Context())
		if err != nil {
			log.Println("client left:", err)
			return
		}
		log.Printf("got: %s", msg)

		if err := conn.Write(r.Context(), msgType, msg); err != nil {
			log.Println("write error:", err)
			return
		}
	}
}

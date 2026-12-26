package sse

import (
	"fmt"
	"log"
	"net/http"
)

func (h *StreamHub) EventsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// TODO: Adjust for prod
	w.Header().Set("Access-Control-Allow-Origin", "*")

	log.Println("Client connected")

	clientChan := make(chan string, 16)
	h.newClient <- clientChan

	rc := http.NewResponseController(w)

	for {
		select {
		case <-r.Context().Done():
			log.Println("Client disconnected")
			h.disconnectClient <- clientChan
			return
		case msg := <-clientChan:
			log.Printf("Received message: %v", msg)
			_, err := fmt.Fprintf(w, "event: message\ndata: %s\n\n", msg)
			if err != nil {
				return
			}
			if err := rc.Flush(); err != nil {
				return
			}
		}
	}
}

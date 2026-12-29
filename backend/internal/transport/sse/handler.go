package sse

import (
	"backend/internal/domain"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func writeMsg[T any](w http.ResponseWriter, rc *http.ResponseController, eventType string, msg T) {
	var data []byte
	var err error

	// data from Snapshot cache already a JSON and message from MQTT needs to be marshaled
	if _, ok := any(msg).([]byte); !ok {
		data, err = json.Marshal(msg)
		if err != nil {
			log.Println(err)
			return
		}
	} else {
		data = any(msg).([]byte)
	}

	_, err = fmt.Fprintf(w, "event:%s\ndata:%s\n\n", eventType, data)
	if err != nil {
		log.Fatal(err)
		return
	}

	if err = rc.Flush(); err != nil {
		log.Fatal(err)
		return
	}
}

func (h *StreamHub) EventsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// TODO: Adjust for prod
	w.Header().Set("Access-Control-Allow-Origin", "*")

	log.Println("Client connected")

	clientChan := make(chan domain.Message, 16)
	h.newClient <- clientChan

	rc := http.NewResponseController(w)

	snapshotJSON, err := h.snapshotSvc.JSON()
	if err != nil {
		log.Println(err)
		return
	}

	writeMsg(w, rc, "snapshot", snapshotJSON)

	for {
		select {
		case <-r.Context().Done():
			log.Println("Client disconnected")
			h.disconnectClient <- clientChan
			return
		case msg := <-clientChan:
			writeMsg(w, rc, msg.EventType, msg)
		}
	}
}

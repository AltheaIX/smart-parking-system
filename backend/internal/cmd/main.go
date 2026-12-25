package main

import (
	"backend/internal/infra"
	"backend/internal/transport/mqtt"
	"backend/internal/transport/sse"
	"log"
	"net/http"
)

const topic = "devices/+/telemetry"

func main() {
	mqttClient := infra.NewMqttClient()

	mqtt.Subscribe(mqttClient, topic, 1, mqtt.HandleMessage)

	http.HandleFunc("/events", sse.EventsHandler)

	server := &http.Server{
		Addr:         ":8080",
		WriteTimeout: 0,
	}

	log.Println("SSE server listening on " + server.Addr)
	log.Fatal(server.ListenAndServe())
}

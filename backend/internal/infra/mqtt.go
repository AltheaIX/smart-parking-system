package infra

import (
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func NewMqttClient() mqtt.Client {
	broker := "tcp://localhost:1883"

	opts := mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID("go-client-01").
		SetAutoReconnect(true).
		SetKeepAlive(30*time.Second).
		// Last Will & Testament: broker publishes this if client disconnects unexpectedly
		SetWill("devices/go-client-01/status", "offline", 1, true)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Failed to connect: %v", token.Error())
		return nil
	}

	log.Println("Connected to mqtt broker")

	return client
}

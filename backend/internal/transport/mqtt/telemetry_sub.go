package mqtt

import (
	"backend/internal/domain"
	"backend/internal/transport/sse"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTT struct {
	StreamHub *sse.StreamHub
}

func (m *MQTT) HandleMessage(_ mqtt.Client, msg mqtt.Message) {
	message := domain.Message{
		BayID:  msg.Topic(),
		Status: domain.BayStatus(msg.Payload()),
	}

	if err := message.Validate(); err != nil {
		log.Println(err)
		return
	}

	m.StreamHub.Broadcast(message)
}

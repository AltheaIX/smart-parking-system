package mqtt

import (
	"backend/internal/transport/sse"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTT struct {
	StreamHub *sse.StreamHub
}

func (m *MQTT) HandleMessage(_ mqtt.Client, msg mqtt.Message) {
	m.StreamHub.Broadcast(string(msg.Payload()))
}

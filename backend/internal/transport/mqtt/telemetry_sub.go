package mqtt

import (
	"fmt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func HandleMessage(client mqtt.Client, msg mqtt.Message) {
	fmt.Printf("Received [%s]: %s\n", msg.Topic(), string(msg.Payload()))
}

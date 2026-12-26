package mqtt

import (
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func Subscribe(client mqtt.Client, topic string, qos byte, handler mqtt.MessageHandler) {
	if token := client.Subscribe(topic, qos, handler); token.Wait() && token.Error() != nil {
		log.Fatalf("Subscribe error: %v", token.Error())
	}

	log.Printf("Subscribed to topic: %s", topic)
}

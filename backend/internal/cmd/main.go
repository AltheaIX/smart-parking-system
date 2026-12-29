package main

import (
	"backend/internal/infra"
	"backend/internal/repository"
	"backend/internal/service"
	"backend/internal/transport/mqtt"
	"backend/internal/transport/sse"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MQTTBroker string
	MQTTTopic  string
	PGDSN      string
	HTTPAddr   string
}

func envOrDefault(key string, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadConfig() (Config, error) {
	if _, err := os.Stat(".env"); err == nil {
		_ = godotenv.Load()
	}

	cfg := Config{
		MQTTBroker: os.Getenv("MQTT_BROKER"),
		MQTTTopic:  os.Getenv("MQTT_TOPIC"),
		PGDSN:      os.Getenv("PG_DSN"),
		HTTPAddr:   envOrDefault("HTTP_ADDR", ":8080"),
	}
	if cfg.MQTTBroker == "" || cfg.PGDSN == "" {
		return Config{}, fmt.Errorf("missing required env vars")
	}
	return cfg, nil
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}

	mqttClient := infra.NewMqttClient(cfg.MQTTBroker)
	db := infra.NewPostgresConn(cfg.PGDSN)

	parkingBayRepo := repository.NewParkingBayRepository(db)

	snapshotSvc := service.NewSnapshotService(parkingBayRepo)
	err = snapshotSvc.Populate()
	if err != nil {
		log.Fatal(err)
	}

	hub := sse.NewStreamHub(snapshotSvc)
	telemetrySvc := service.NewTelemetryService(parkingBayRepo, snapshotSvc, hub)

	MQTT := &mqtt.MQTT{
		StreamHub:        hub,
		TelemetryService: telemetrySvc,
	}

	mqtt.Subscribe(mqttClient, cfg.MQTTTopic, 1, MQTT.HandleMessage)

	http.HandleFunc("/events", hub.EventsHandler)

	server := &http.Server{
		Addr:         ":8080",
		WriteTimeout: 0,
	}

	log.Println("SSE server listening on " + server.Addr)
	log.Fatal(server.ListenAndServe())
}

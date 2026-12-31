#include <Arduino.h>
#include <WiFi.h>
#include <PubSubClient.h>
#include "secrets.h"

// Concrete publish topic matching broker subscription "devices/+/telemetry"
String telemetryTopic;
String clientId;

// --- HC-SR04 Pins ---
constexpr int PIN_TRIG = 25; // D25
constexpr int PIN_ECHO = 26; // D26

// --- Calibration Placeholder (meters) ---
// Tune this threshold after testing real-world readings.
constexpr float THRESHOLD_METERS = 1.0f;

// --- Timing ---
constexpr unsigned long MEASURE_INTERVAL_MS = 500;
constexpr unsigned long RECONNECT_INTERVAL_MS = 3000;
constexpr unsigned long PULSE_TIMEOUT_US = 30000; // ~5m max range

WiFiClient wifiClient;
PubSubClient mqttClient(wifiClient);

unsigned long lastMeasureMs = 0;
unsigned long lastReconnectMs = 0;

float measureDistanceMeters() {
  digitalWrite(PIN_TRIG, LOW);
  delayMicroseconds(2);
  digitalWrite(PIN_TRIG, HIGH);
  delayMicroseconds(10);
  digitalWrite(PIN_TRIG, LOW);

  unsigned long durationUs = pulseIn(PIN_ECHO, HIGH, PULSE_TIMEOUT_US);
  if (durationUs == 0) {
    return -1.0f; // Out of range / timeout
  }

  // Speed of sound ~343 m/s -> round-trip in meters: (us * 0.000343) / 2
  return (durationUs * 0.0001715f);
}

void ensureWiFi() {
  if (WiFi.status() == WL_CONNECTED) {
    return;
  }
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASS);

  unsigned long start = millis();
  while (WiFi.status() != WL_CONNECTED && (millis() - start) < 10000) {
    delay(250);
  }
}

void ensureMQTT() {
  if (mqttClient.connected()) {
    return;
  }
  unsigned long now = millis();
  if (now - lastReconnectMs < RECONNECT_INTERVAL_MS) {
    return;
  }
  lastReconnectMs = now;

  Serial.printf("[MQTT] Connecting to %s:%u as %s...\n",
                MQTT_HOST, MQTT_PORT, clientId.c_str());

  if (mqttClient.connect(clientId.c_str())) {
    Serial.println("[MQTT] Connected");
  } else {
    Serial.printf("[MQTT] Connect failed, rc=%d\n", mqttClient.state());
  }
}

void setup() {
  Serial.begin(115200);

  pinMode(PIN_TRIG, OUTPUT);
  pinMode(PIN_ECHO, INPUT);
  digitalWrite(PIN_TRIG, LOW);

  clientId = String("esp32-clientn-") + DEVICE_ID;
  telemetryTopic = String("devices/") + DEVICE_ID + "/telemetry";

  mqttClient.setServer(MQTT_HOST, MQTT_PORT);
  mqttClient.setKeepAlive(30);

  ensureWiFi();
}

void loop() {
  ensureWiFi();
  if (WiFi.status() == WL_CONNECTED) {
    ensureMQTT();
    mqttClient.loop();
  }

  unsigned long now = millis();
  if (now - lastMeasureMs < MEASURE_INTERVAL_MS) {
    return;
  }
  lastMeasureMs = now;

  float distanceM = measureDistanceMeters();
  if (distanceM < 0.0f) {
    Serial.println("HC-SR04 timeout / out of range");
    return;
  }

  const char* state = (distanceM <= THRESHOLD_METERS) ? "occupied" : "free";

  Serial.printf("Distance: %.2f m -> %s\n", distanceM, state);

  if (mqttClient.connected()) {
    const bool retained = true;
    Serial.printf("[MQTT] Publishing -> topic=%s payload=%s retain=%s\n",
                  telemetryTopic.c_str(),
                  state,
                  retained ? "true" : "false");

    if (mqttClient.publish(telemetryTopic.c_str(), state, retained)) {
      Serial.printf("[MQTT] Publish OK (state=%d)\n", mqttClient.state());
    } else {
      Serial.printf("[MQTT] Publish FAILED (rc=%d)\n", mqttClient.state());
    }
  }
}
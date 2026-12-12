#include "mqtt_client.h"
#include "config.h"

MqttManager::MqttManager() : client(espClient) {}

void MqttManager::init() {
    setupWifi();
    client.setServer(MQTT_SERVER, MQTT_PORT);
}

void MqttManager::setupWifi() {
    delay(10);
    Serial.println();
    Serial.print("Connecting to ");
    Serial.println(WIFI_SSID);

    WiFi.begin(WIFI_SSID, WIFI_PASSWORD);

    while (WiFi.status() != WL_CONNECTED) {
        delay(500);
        Serial.print(".");
    }

    Serial.println("");
    Serial.println("WiFi connected");
    Serial.println("IP address: ");
    Serial.println(WiFi.localIP());
}

void MqttManager::reconnectMqtt() {
    // Loop until we're reconnected
    while (!client.connected()) {
        Serial.print("Attempting MQTT connection...");
        // Attempt to connect
        if (client.connect(MQTT_CLIENT_ID)) {
            Serial.println("connected");
        } else {
            Serial.print("failed, rc=");
            Serial.print(client.state());
            Serial.println(" try again in 5 seconds");
            // Wait 5 seconds before retrying
            delay(5000);
        }
    }
}

void MqttManager::loop() {
    if (!client.connected()) {
        reconnectMqtt();
    }
    client.loop();
}

bool MqttManager::isConnected() {
    return client.connected();
}

bool MqttManager::publishWeight(float weight) {
    if (!client.connected()) {
        return false;
    }
    String payload = String(weight, 2);
    bool sent = client.publish(MQTT_TOPIC_WEIGHT, payload.c_str());
    Serial.print("Published weight: ");
    Serial.println(payload);
    return sent;
}

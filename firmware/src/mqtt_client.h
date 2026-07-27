#ifndef MQTT_CLIENT_H
#define MQTT_CLIENT_H

#include <PubSubClient.h>
#include <WiFi.h>

class MqttManager {
public:
    MqttManager();
    void init();
    void loop();
    bool isConnected();
    void publishWeight(float weight);

private:
    void setupWifi();
    void reconnectMqtt();
    
    WiFiClient espClient;
    PubSubClient client;
};

#endif // MQTT_CLIENT_H

#include <Arduino.h>
#include "config.h"
#include "display.h"
#include "scale.h"
#include "mqtt_client.h"

DisplayManager displayManager;
ScaleManager scaleManager;
MqttManager mqttManager;

unsigned long lastReadTime = 0;
bool loadOnScale = false; // true while non-zero readings have been published and no zero sent yet

void setup() {
    Serial.begin(115200);
    
    // Initialize Display
    displayManager.init();
    displayManager.showBootScreen();
    
    // Initialize Scale
    scaleManager.init();
    
    // Initialize MQTT and WiFi
    mqttManager.init();
    
    delay(2000); // Allow time to read boot screen
}

void loop() {
    mqttManager.loop();
    
    unsigned long currentMillis = millis();
    if (currentMillis - lastReadTime >= READ_INTERVAL_MS) {
        lastReadTime = currentMillis;
        
        // Read Weight
        float weight = scaleManager.getWeight();
        
        if (weight < 0 && weight > -0.5) {
            // Noise near zero, clamp to zero
            weight = 0;
        }

        // Update Display
        displayManager.showWeight(weight, mqttManager.isConnected());
        
        // Publish to MQTT
        if (weight > 0.05) { // Only publish if there's significant weight
            mqttManager.publishWeight(weight);
            loadOnScale = true;
        } else if (loadOnScale) {
            // The load has left: send one zero so the backend can re-arm for the next load.
            // If the broker is unreachable, keep retrying on later cycles.
            if (mqttManager.publishWeight(0.0f)) {
                loadOnScale = false;
            }
        }
    }
}

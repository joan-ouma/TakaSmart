#include "scale.h"
#include "config.h"
#include <Arduino.h>

ScaleManager::ScaleManager() {}

void ScaleManager::init() {
    scale.begin(LOADCELL_DOUT_PIN, LOADCELL_SCK_PIN);
    scale.set_scale(CALIBRATION_FACTOR);
    scale.tare(); // Reset the scale to 0
}

float ScaleManager::getWeight() {
    if (scale.is_ready()) {
        float weight = scale.get_units(5); // Average of 5 readings
        return (weight < 0) ? 0.0 : weight;
    } else {
        Serial.println("HX711 not found.");
        return -1.0;
    }
}

void ScaleManager::tare() {
    scale.tare();
}

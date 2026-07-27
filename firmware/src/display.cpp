#include "display.h"
#include "config.h"
#include <Wire.h>

#define OLED_RESET -1
#define SCREEN_ADDRESS 0x3C

DisplayManager::DisplayManager() : display(SCREEN_WIDTH, SCREEN_HEIGHT, &Wire, OLED_RESET) {}

void DisplayManager::init() {
    Wire.begin(OLED_SDA_PIN, OLED_SCL_PIN);
    if (!display.begin(SSD1306_SWITCHCAPVCC, SCREEN_ADDRESS)) {
        Serial.println(F("SSD1306 allocation failed"));
        for (;;); // Don't proceed, loop forever
    }
    display.clearDisplay();
    display.setTextColor(SSD1306_WHITE);
    display.display();
}

void DisplayManager::showBootScreen() {
    display.clearDisplay();
    display.setTextSize(2);
    display.setCursor(10, 20);
    display.println(F("TakaSmart"));
    display.setTextSize(1);
    display.setCursor(30, 45);
    display.println(F("Initializing..."));
    display.display();
}

void DisplayManager::showWeight(float weight, bool mqttConnected) {
    display.clearDisplay();
    
    // Status Bar
    display.setTextSize(1);
    display.setCursor(0, 0);
    if (mqttConnected) {
        display.print(F("MQTT: OK"));
    } else {
        display.print(F("MQTT: --"));
    }

    // Weight Display
    display.setTextSize(3);
    display.setCursor(0, 25);
    if (weight < 0) weight = 0; // Prevent negative weights on display
    display.print(weight, 2);
    
    display.setTextSize(1);
    display.setCursor(95, 40);
    display.print(F(" kg"));

    display.display();
}

void DisplayManager::showError(const char* errorMessage) {
    display.clearDisplay();
    display.setTextSize(1);
    display.setCursor(0, 0);
    display.println(F("ERROR:"));
    display.setCursor(0, 20);
    display.println(errorMessage);
    display.display();
}

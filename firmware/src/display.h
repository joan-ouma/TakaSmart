#ifndef DISPLAY_H
#define DISPLAY_H

#include <Adafruit_GFX.h>
#include <Adafruit_SSD1306.h>

class DisplayManager {
public:
    DisplayManager();
    void init();
    void showBootScreen();
    void showWeight(float weight, bool mqttConnected);
    void showError(const char* errorMessage);

private:
    Adafruit_SSD1306 display;
};

#endif // DISPLAY_H

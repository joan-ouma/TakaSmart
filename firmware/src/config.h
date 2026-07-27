#ifndef CONFIG_H
#define CONFIG_H

// WiFi Config
#define WIFI_SSID "TakaSmart_Weighbridge"
#define WIFI_PASSWORD "taka1234"

// MQTT Config
#define MQTT_SERVER "192.168.1.100"
#define MQTT_PORT 1883
#define MQTT_TOPIC_WEIGHT "takasmart/weighbridge/01/weight"
#define MQTT_CLIENT_ID "TakaSmart_Scale_01"

// HX711 Load Cell Pins
#define LOADCELL_DOUT_PIN 18
#define LOADCELL_SCK_PIN 19
#define CALIBRATION_FACTOR -7050.0 // Default calibration factor

// I2C OLED Display Pins
#define OLED_SDA_PIN 21
#define OLED_SCL_PIN 22
#define SCREEN_WIDTH 128
#define SCREEN_HEIGHT 64

// Main loop timing
#define READ_INTERVAL_MS 1000

#endif // CONFIG_H

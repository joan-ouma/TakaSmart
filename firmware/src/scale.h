#ifndef SCALE_H
#define SCALE_H

#include "HX711.h"

class ScaleManager {
public:
    ScaleManager();
    void init();
    float getWeight();
    void tare();

private:
    HX711 scale;
};

#endif // SCALE_H

# TakaSmart 

**Decentralized Waste-to-Value Weighbridge and Automated Payout System**

TakaSmart is an IoT-enabled weighbridge system designed to bridge the digital infrastructure gap in the circular economy. By linking physical material weight directly to automated Daraja B2C financial payouts, TakaSmart eliminates manual data entry, prevents fraud, and ensures instant, fair compensation for waste collectors.

---

## Table of Contents
- [Features](#features)
- [System Architecture](#system-architecture)
- [Tech Stack](#tech-stack)
- [Implementation Roadmap](#implementation-roadmap)
- [Getting Started](#getting-started)
- [License](#license)

---

## Features

- **Automated Weight Logging**: Smart weighbridge automatically registers exact weight without human intervention using Load Cells and HX711 Amplifiers.
- **Algorithmic Valuation**: Cloud backend instantly calculates the payout value based on real-time market prices for specific material grades.
- **Instant M-Pesa Payout**: Automatically triggers a Safaricom Daraja B2C API call, depositing funds directly into the waste collector's M-Pesa account. Each load is paid exactly once, after its weight has held steady for a short settle period.
- **Traceability & Reporting**: Provides recycling center managers with a live dashboard to monitor total daily tonnage, track funds, and generate automated ESG compliance reports.

##  System Architecture

The architecture is designed for high availability and tamper-proof data logging, combining edge computing with highly concurrent cloud microservices.

### 1. Hardware Edge
- **Microcontroller**: ESP32 module for robust processing and reliable Wi-Fi/Bluetooth data transmission.
- **Sensors**: Industrial-grade Load Cells connected to HX711 Amplifiers to measure physical weight.
- **User Interface**: LCD/OLED display attached to the ESP32 showing registered weight and calculated payout amount in real-time.

### 2. Backend Infrastructure
- **Microservices**: Go-based services handle core logic. An MQTT worker continuously ingests payloads from the ESP32, while a decoupled financial worker manages Daraja B2C API calls.
- **Load Settling**: The weighbridge publishes about once a second while anything is on the scale, so the backend's settler turns that stream into one payout per load. A load pays once its weight stays within tolerance for the settle period. The settler then locks until the scale clears, either by a zero reading or by silence past a timeout. The armed state is saved to PostgreSQL before payment, so a restart cannot pay the same load twice.
- **Daraja Callbacks**: Payout results arrive as Daraja result callbacks. Each payout is marked completed or failed when its callback is received. Callback routes are protected by a secret path segment, since Daraja does not sign callbacks.
- **Event Pipeline**: MQTT broker securely routes weight telemetry from the ESP32 up to the server. The firmware publishes the weight in kilograms to a single topic, and sends one `0.00` reading when the load leaves so the backend can re-arm immediately.
- **Database**: PostgreSQL serves as the immutable ledger for collector data, transaction history, and dynamic pricing tables.

### 3. Frontend Dashboard
- **User Interface**: A fast, responsive web portal providing a live dashboard for monitoring operations.

## Tech Stack

- **Hardware**: C++, ESP32, HX711, Load Cells
- **Backend**: Golang, MQTT, PostgreSQL, Safaricom Daraja API
- **Frontend**: React, Vite, Tailwind CSS
- **Deployment**: Docker, Ubuntu Linux

## Implementation Roadmap

- [x] **Hardware Calibration**: Assemble the ESP32 and load cells, writing the C++ firmware to calibrate the HX711 amplifier for accurate metric readouts.
- [x] **Backend Integration**: Develop the Go microservices on the Ubuntu environment, setting up the PostgreSQL schema to map collector IDs to their respective M-Pesa numbers.
- [x] **Financial Sandbox**: Integrate and test the Safaricom Daraja B2C API within the developer sandbox to simulate automated payouts based on weight thresholds.
- [x] **Frontend Dashboard**: Finalize the React/Vite admin dashboard and connect it to the live backend API and MQTT broker.
- [x] **Deployment**: Containerize the entire platform using Docker for live deployment.

##  Getting Started

*(Instructions on how to set up the project locally will be added here as the project matures.)*

##  License

This project is licensed under the MIT License.

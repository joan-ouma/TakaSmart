PROJECT PROPOSAL: TakaSmart

Title: Decentralized Waste-to-Value Weighbridge and Automated Payout System

Prepared By: Joan Akello Ouma – Electronics & Computer Engineering

Date: July 2026
1. Executive Summary

Africa's circular economy is growing rapidly, but the digital infrastructure needed to support it has not kept pace. Across Kenya, millions of informal waste pickers and collectors operate in disconnected systems with fragmented supply chains, making it difficult to access finance or ensure the traceability of recovered materials. TakaSmart addresses this infrastructure gap by introducing a decentralized, IoT-enabled weighbridge system. By linking physical material weight directly to an automated Daraja B2C financial payout, this system eliminates manual data entry, prevents fraud, and ensures instant, fair compensation for waste collectors.
2. Problem Statement

The current private waste management and recycling sector relies heavily on informal, manual processes:

    Manual Weighing Errors & Fraud: At collection points, plastics and scrap are weighed manually. This process is prone to human error, tampering, and disputes over the exact weight and value of the materials.

    Delayed Compensation: Waste collectors often wait days or weeks for bulk buyers to process payments, severely impacting their daily livelihoods and economic empowerment.

    Lack of Traceability: County waste authorities and recycling plants require accurate data on waste disposal quantities to monitor landfill airspace and report to environmental bodies like NEMA. However, most operations still rely on paper records.

3. Proposed Solution

TakaSmart digitizes the point of exchange by transforming a standard weighing scale into an automated financial gateway.

    Automated Weight Logging: A waste collector places sorted plastics (e.g., PET bottles) onto a smart weighbridge. The hardware automatically registers the exact weight without human intervention.

    Algorithmic Valuation: The cloud backend instantly calculates the payout value based on real-time market prices for that specific material grade.

    Instant M-Pesa Payout: The system automatically triggers a Daraja B2C (Business-to-Customer) API call, depositing the funds directly into the waste collector's M-Pesa account before they even leave the collection center.

4. System Architecture & Components

The architecture is designed for high availability and tamper-proof data logging, combining edge computing with highly concurrent cloud microservices.
4.1. The Hardware Edge (Embedded C++)

    Microcontroller: ESP32 module, strictly selected for its robust processing power and reliable Wi-Fi/Bluetooth capabilities for continuous data transmission.

    Sensors (Weighing Mechanism): Industrial-grade Load Cells connected to HX711 Amplifiers to measure the exact physical weight of the deposited waste.

    User Interface (Edge): A simple LCD/OLED display attached to the ESP32 to show the collector the registered weight and the calculated payout amount in real-time.

4.2. The Backend Infrastructure (Golang & Ubuntu)

    Server Environment: The deployment and development environments are strictly standardized on Ubuntu Linux to ensure seamless containerization and consistent performance for backend operations.

    Microservices: Go-based services handle the core logic. One service continuously ingests the MQTT payload from the ESP32, while a decoupled financial worker strictly manages the Daraja B2C API calls to prevent transaction timeouts.

    Event Pipeline: An MQTT broker securely routes the weight telemetry from the ESP32 weighbridge up to the Ubuntu server.

    Database: PostgreSQL serves as the immutable ledger. It stores the registered waste collectors' phone numbers, historical transaction weights, and dynamic pricing tables for different recyclable materials.

4.3. The Frontend Dashboard (Next.js 14)

    User Interface: A fast, responsive web portal built with Next.js and styled using Tailwind CSS.

    Features: Provides recycling center managers with a live dashboard to monitor total daily tonnage, track funds disbursed via M-Pesa, and generate automated ESG (Environmental, Social, and Governance) compliance reports for regulatory bodies.

5. Implementation Roadmap

    - [x] **Hardware Calibration**: Assemble the ESP32 and load cells, writing the C++ firmware to calibrate the HX711 amplifier for accurate metric readouts. *(Initialized)*

    - [x] **Backend Integration**: Develop the Go microservices on the Ubuntu environment, setting up the PostgreSQL schema to map collector IDs to their respective M-Pesa numbers. *(Initialized)*

    - [x] **Financial Sandbox**: Integrate and test the Safaricom Daraja B2C API within the developer sandbox to simulate automated payouts based on weight thresholds. *(Stubbed)*

    - [ ] **Frontend & Deployment**: Finalize the Next.js admin dashboard and containerize the entire platform using Docker for live deployment.

6. Conclusion

TakaSmart is more than a weighing scale; it is the digital infrastructure for a circular economy. By merging IoT hardware with financial APIs, this platform provides an enterprise-grade solution that brings transparency, speed, and dignity to the informal recycling sector.
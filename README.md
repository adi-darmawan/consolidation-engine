# 📦 Enterprise Logistics Consolidation Engine

An enterprise-grade, mid-to-last-mile logistics backend engine built with Go (Golang). This engine intelligently processes, groups, and consolidates warehouse packages based on strict real-world logistics parameters to optimize dispatch operations and packaging efficiency.

## ✨ Core Features (Module 1)

*   🌡️ **Temperature Segregation:** Strictly isolates items based on temperature classes (`FROZEN`, `CHILLED`, `DRY`). Prevents cross-contamination within consolidation bags.
*   ⚡ **Service Collision Avoidance:** Ensures packages with different delivery SLAs (e.g., `SAMEDAY` vs. `REGULAR`) are never grouped together, maintaining delivery commitments.
*   ⏰ **SLA Panic Trigger (Time-Aware):** Continuously monitors the `cut_off_time`. If a single item is within a 2-hour threshold of its dispatch deadline, the engine bypasses consolidation and forces a `SINGLE_READY` state for immediate dispatch.
*   📦 **Smart Packaging Algorithm:** Calculates the cumulative volumetric weight (cm³) of grouped items and automatically suggests optimal warehouse packaging (e.g., Polybag, Carton Size S/M/L).
*   🛡️ **Concurrency Safe:** Utilizes PostgreSQL row-level locking (`FOR UPDATE SKIP LOCKED`) to prevent race conditions and double-processing during high-throughput parallel batch processing.
*   🧹 **Smart Address Normalization:** Automatically cleanses, standardizes, and strips whitespace/special characters from destination addresses to maximize consolidation accuracy.
*   🚀 **High-Performance Seeder:** Includes a built-in bulk data injector capable of generating and inserting 500 randomized, complex orders instantly for stress-testing.

## 🛠️ Tech Stack

*   **Language:** Go (Golang)
*   **Web Framework:** Gin HTTP Framework
*   **ORM:** GORM
*   **Database:** PostgreSQL

## 🚀 Getting Started

### Prerequisites
*   Go 1.19 or higher
*   PostgreSQL running locally or via Docker

### Installation

1. **Clone the repository:**
   ```bash
   git clone [https://github.com/adi-darmawan/consolidation-engine.git](https://github.com/adi-darmawan/consolidation-engine.git)
   cd consolidation-engine

   Setup the Database:
Create a PostgreSQL database named consolidation_db.

SQL
CREATE DATABASE consolidation_db;
Note: Update the DSN connection string in config/database.go if your PostgreSQL username/password differs from the default (user=postgres password=postgres).

Install Dependencies:

Bash
go mod tidy
Run the Application:
The application utilizes GORM's AutoMigrate to instantly build the database schema upon starting.

Bash
go run main.go
📡 API Endpoints
The engine provides several endpoints to simulate and execute warehouse operations.

1. Trigger Consolidation Engine
Executes the core algorithm to scan PENDING orders, group them, generate routing instructions, and handle SLA panic dispatches.

URL: /api/v1/consolidation/trigger

Method: POST

Body: None

2. Inject Single Dummy Order
URL: /api/v1/order/dummy

Method: POST

Body:

JSON
{
    "store_name": "Wagyu Meat Shop",
    "customer_id": "CUST-999",
    "address": "Setagaya-ku, Tokyo 1-2-3",
    "zip_code": "154-0001",
    "item_name": "Premium Beef (Frozen)",
    "quantity": 1,
    "hub_id": "HUB-TOKYO-01",
    "weight": 1.5,
    "volume": 6000, 
    "temperature_class": "FROZEN",
    "service_type": "SAMEDAY",
    "cut_off_time": "2026-06-30T10:00:00+07:00"
}
3. Bulk Data Seeder (Stress Test)
Injects 500 randomized orders with varying constraints (temperature, SLA, dimensions) into the database in milliseconds.

URL: /api/v1/order/seed

Method: POST

Body: None

## 🛡️ Robustness & Performance Testing Report

To ensure production-grade reliability, the engine underwent rigorous **Negative Testing** and **High-Throughput Batch Load Testing** mimicking actual warehouse surge conditions.

### 1. Robust Input Validation (Negative Testing)
The engine utilizes a strict middleware layer powered by the Go Playground Validator and RFC3339 datetime specifications to intercept and drop corrupted/malformed payloads before touching the database pipeline:
* **Missing Payload Defense:** Automatically rejects requests missing critical logistics entities (e.g., `HubID`, `TemperatureClass`, `ServiceType`) via standard field-level validation tags.
* **Physical Boundary Enforcement:** Rejects logical anomalies such as negative or zero values for parcel weight and volume using the `gt=0` constraint.
* **Strict Temporal Parsing:** Fails immediately with clean error handling upon encountering non-standard or human-ambiguous string formats injected into the time parameters (e.g., attempting to parse informal phrases like *"besok sore sehabis maghrib"*), preserving system determinism.

### 2. Concurrency & Integrity Test (500 Batch Surge)
Using the built-in High-Performance Seeder, **500 randomized, highly-constrained payloads** were injected simultaneously into the engine to simulate peak-hour warehouse dispatch operations.

**Key Observations:**
* **Zero Data Corruption:** The engine successfully isolated conflicting parameters under heavy concurrent load. Items bound for different destination types, mismatching SLA priorities, or clashing temperature fields (e.g., `DRY` vs `FROZEN`) were perfectly segregated into isolated consolidation bags.
* **Synchronized State Changes:** Thanks to optimized PostgreSQL transaction handling and efficient connection pooling configuration in Go, the engine mass-migrated state transitions (e.g., setting records to `HOLD_CONSOLIDATED` with mapped group IDs) within a single identical millisecond window (`18:38:23.xxxxxx`) across multiple CPU threads without encountering locks or race conditions.

🗺️ Roadmap
[x] Module 1: Smart Consolidation & Segregation Engine.

[ ] Module 2: State Machine & Smart Redelivery Engine (Saihaitatsu) - Handling failed deliveries and automated rescheduling based on customer predictive availability.

📄 License
This project is licensed under the MIT License.
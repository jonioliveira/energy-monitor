# Energy Monitor - Architecture Documentation

## System Overview

This document describes the scalable architecture for collecting energy data from Shelly devices across multiple locations and displaying it in real-time.

## Problem Statement

1. **Remote Access**: Shelly devices are on local networks behind NAT/firewalls
2. **Scalability**: Need to handle 100s-1000s of devices across multiple locations
3. **Real-time Monitoring**: Users need live energy consumption data
4. **Grid Measurement**: Accurately measure energy intake from electrical grid

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    LOCATION (Home/Building)                  │
│                                                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                 │
│  │ Shelly   │  │ Shelly   │  │ Shelly   │  ← Energy       │
│  │ Device 1 │  │ Device 2 │  │ Device 3 │    Monitors     │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘                 │
│       │             │              │                        │
│       └─────────────┴──────────────┘                       │
│                     │                                       │
│              ┌──────▼──────┐                               │
│              │   Gateway   │ ← Raspberry Pi/              │
│              │   Agent     │   Docker Container            │
│              └──────┬──────┘   (Polls devices locally)    │
│                     │                                       │
└─────────────────────┼───────────────────────────────────────┘
                      │ HTTPS/WSS/MQTT over Internet
                      │ (Outbound connection - no port forwarding!)
                      ▼
┌─────────────────────────────────────────────────────────────┐
│                      CLOUD BACKEND                           │
│                                                              │
│  ┌────────────────┐    ┌──────────────┐                    │
│  │ Message Broker │    │  TimeSeries  │                    │
│  │ (MQTT Broker)  │───▶│  Database    │                    │
│  │  NATS/Mosquitto│    │ (TimescaleDB)│                    │
│  └───────┬────────┘    └──────────────┘                    │
│          │                     ▲                             │
│          ▼                     │                             │
│  ┌────────────────┐           │                             │
│  │  Data          │───────────┘                             │
│  │  Processor     │                                         │
│  │  Service       │                                         │
│  └────────────────┘    ┌──────────────┐                    │
│                        │  PostgreSQL  │                    │
│                        │  (Metadata,  │                    │
│                        │   Users,     │                    │
│                        │   Devices)   │                    │
│                        └──────┬───────┘                    │
│                               │                             │
│  ┌────────────────┐          │                             │
│  │   REST API     │◀─────────┘                            │
│  │   (Your Go     │                                         │
│  │    Backend)    │◀────── HTTPS ──────┐                  │
│  └────────────────┘                     │                   │
└─────────────────────────────────────────┼───────────────────┘
                                          │
                                          ▼
                                  ┌──────────────┐
                                  │   Frontend   │
                                  │  (Next.js)   │
                                  └──────────────┘
```

## Components

### 1. Gateway Agent (Edge Device)

**Purpose**: Bridges local Shelly devices to cloud backend

**Technology**: Go binary (can run on Raspberry Pi, NUC, or any Linux machine)

**Responsibilities**:
- Discover Shelly devices on local network (mDNS/manual config)
- Poll device metrics every 5-60 seconds (configurable)
- Batch and compress data before sending
- Maintain persistent connection to cloud (MQTT/WebSocket)
- Handle offline scenarios (local buffering)
- Auto-reconnect on network failures

**Configuration**:
```yaml
# gateway-config.yaml
gateway:
  id: "location-home-001"
  location: "Home"
  poll_interval: 10s

cloud:
  mqtt_broker: "mqtts://mqtt.yourdomain.com:8883"
  api_endpoint: "https://api.yourdomain.com"
  auth_token: "gateway-jwt-token"

devices:
  - name: "Grid Main Meter"
    type: "shelly-em"
    ip: "192.168.1.100"
    role: "grid_meter"

  - name: "Solar Inverter"
    type: "shelly-em"
    ip: "192.168.1.101"
    role: "solar_meter"

  - name: "Living Room"
    type: "shelly-plug"
    ip: "192.168.1.102"
    role: "circuit_meter"
```

**Data Collection**:
```go
// Example Shelly EM API response
// GET http://192.168.1.100/status
{
  "emeters": [{
    "power": 2350.5,        // Watts (instantaneous)
    "reactive": 120.3,      // Reactive power
    "voltage": 120.1,       // Volts
    "is_valid": true,
    "total": 12458.9,       // Total Wh since reset
    "total_returned": 0.0   // Exported to grid
  }],
  "timestamp": 1700000000
}
```

### 2. Message Broker (MQTT/NATS)

**Purpose**: Handle real-time data ingestion from 1000s of gateways

**Technology Options**:
- **MQTT** (Mosquitto/EMQX): Standard IoT protocol, great ecosystem
- **NATS**: High-performance, simpler than Kafka for this use case
- **Kafka**: If you need guaranteed ordering and replay capabilities

**Recommendation**: Start with **NATS** or **MQTT**

**Topic Structure**:
```
energy/{gateway_id}/metrics
energy/{gateway_id}/status
energy/{gateway_id}/alerts
```

**Message Format** (JSON):
```json
{
  "gateway_id": "location-home-001",
  "device_id": "shelly-em-grid-001",
  "device_role": "grid_meter",
  "timestamp": "2025-11-19T10:30:00Z",
  "metrics": {
    "power": 2350.5,
    "voltage": 120.1,
    "current": 19.6,
    "energy_total": 12458.9,
    "energy_returned": 0.0,
    "power_factor": 0.95
  }
}
```

### 3. Data Processor Service

**Purpose**: Subscribe to message broker, process and store metrics

**Technology**: Go service (can be part of your existing backend)

**Responsibilities**:
- Subscribe to MQTT topics
- Validate incoming data
- Calculate derived metrics (cost, net consumption, etc.)
- Write to TimeSeries database (bulk insert for performance)
- Trigger alerts if thresholds exceeded
- Publish WebSocket events to frontend clients

**Processing Pipeline**:
```
MQTT Message → Validate → Enrich → Store TimeSeries → Update Cache → Notify WebSocket
```

### 4. TimeSeries Database

**Purpose**: Store high-volume time-series energy metrics

**Technology Options**:
- **TimescaleDB** (PostgreSQL extension) - Recommended
  - SQL interface (familiar)
  - Integrates with existing PostgreSQL
  - Automatic partitioning and compression

- **InfluxDB**
  - Purpose-built for time-series
  - Great query language (Flux)
  - Separate database to manage

**Recommendation**: **TimescaleDB** since you already have PostgreSQL

**Schema**:
```sql
-- Enable TimescaleDB extension
CREATE EXTENSION IF NOT EXISTS timescaledb;

-- Energy metrics table
CREATE TABLE energy_metrics (
    time TIMESTAMPTZ NOT NULL,
    gateway_id VARCHAR(50) NOT NULL,
    device_id VARCHAR(50) NOT NULL,
    device_role VARCHAR(20) NOT NULL,  -- 'grid_meter', 'solar_meter', 'circuit_meter'
    location_id UUID REFERENCES locations(id),

    -- Instantaneous metrics
    power DOUBLE PRECISION,              -- Watts
    voltage DOUBLE PRECISION,            -- Volts
    current DOUBLE PRECISION,            -- Amps
    power_factor DOUBLE PRECISION,       -- 0.0 - 1.0

    -- Cumulative metrics
    energy_imported DOUBLE PRECISION,    -- Wh (from grid)
    energy_exported DOUBLE PRECISION,    -- Wh (to grid)

    -- Metadata
    is_valid BOOLEAN DEFAULT true
);

-- Create hypertable (TimescaleDB magic)
SELECT create_hypertable('energy_metrics', 'time');

-- Create indexes
CREATE INDEX idx_energy_gateway ON energy_metrics (gateway_id, time DESC);
CREATE INDEX idx_energy_device ON energy_metrics (device_id, time DESC);
CREATE INDEX idx_energy_location ON energy_metrics (location_id, time DESC);

-- Enable compression (saves 90%+ storage)
ALTER TABLE energy_metrics SET (
    timescaledb.compress,
    timescaledb.compress_segmentby = 'gateway_id,device_id'
);

-- Auto-compress data older than 7 days
SELECT add_compression_policy('energy_metrics', INTERVAL '7 days');

-- Retention policy (optional - delete data older than 2 years)
SELECT add_retention_policy('energy_metrics', INTERVAL '2 years');
```

### 5. PostgreSQL (Metadata)

**Purpose**: Store user accounts, device registrations, locations, alerts

**Tables**:
```sql
-- Locations (homes, buildings, etc.)
CREATE TABLE locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    name VARCHAR(100) NOT NULL,
    address TEXT,
    timezone VARCHAR(50) DEFAULT 'UTC',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Gateway registrations
CREATE TABLE gateways (
    id VARCHAR(50) PRIMARY KEY,  -- gateway-001, etc.
    location_id UUID REFERENCES locations(id),
    name VARCHAR(100),
    status VARCHAR(20) DEFAULT 'offline',  -- 'online', 'offline', 'error'
    last_seen TIMESTAMPTZ,
    version VARCHAR(20),
    auth_token TEXT NOT NULL,  -- JWT for gateway authentication
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Device registrations
CREATE TABLE devices (
    id VARCHAR(50) PRIMARY KEY,  -- shelly-em-001, etc.
    gateway_id VARCHAR(50) REFERENCES gateways(id),
    location_id UUID REFERENCES locations(id),
    name VARCHAR(100) NOT NULL,
    device_type VARCHAR(50) NOT NULL,  -- 'shelly-em', 'shelly-3em', etc.
    device_role VARCHAR(20) NOT NULL,  -- 'grid_meter', 'solar_meter', etc.
    ip_address INET,
    status VARCHAR(20) DEFAULT 'unknown',
    metadata JSONB,  -- Store device-specific config
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Energy alerts/thresholds
CREATE TABLE alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    location_id UUID REFERENCES locations(id),
    device_id VARCHAR(50) REFERENCES devices(id),
    alert_type VARCHAR(50) NOT NULL,  -- 'power_threshold', 'cost_limit', etc.
    threshold_value DOUBLE PRECISION,
    comparison VARCHAR(10) NOT NULL,  -- '>', '<', '==', etc.
    is_active BOOLEAN DEFAULT true,
    notification_channels JSONB,  -- ['email', 'sms', 'push']
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

### 6. REST API (Existing Go Backend)

**New Endpoints**:

```go
// Gateway Management
POST   /api/v1/gateways                 // Register new gateway
GET    /api/v1/gateways                 // List user's gateways
GET    /api/v1/gateways/:id             // Get gateway details
DELETE /api/v1/gateways/:id             // Unregister gateway

// Device Management
POST   /api/v1/devices                  // Register new device
GET    /api/v1/devices                  // List user's devices
GET    /api/v1/devices/:id              // Get device details
PUT    /api/v1/devices/:id              // Update device config
DELETE /api/v1/devices/:id              // Remove device

// Metrics & Analytics
GET    /api/v1/metrics/realtime/:device_id        // Last reading
GET    /api/v1/metrics/history/:device_id         // Historical data
GET    /api/v1/metrics/summary/:location_id       // Aggregated summary
GET    /api/v1/energy/grid/:location_id           // Grid import/export
GET    /api/v1/energy/cost/:location_id           // Cost calculation

// WebSocket (real-time updates)
WS     /api/v1/ws/metrics                         // Live metric stream
```

**Example Response**:
```json
// GET /api/v1/energy/grid/:location_id?from=2025-11-19T00:00:00Z&to=2025-11-19T23:59:59Z
{
  "location_id": "uuid-here",
  "period": {
    "from": "2025-11-19T00:00:00Z",
    "to": "2025-11-19T23:59:59Z"
  },
  "grid": {
    "total_imported_kwh": 45.2,     // Consumed from grid
    "total_exported_kwh": 12.8,     // Sent to grid (solar surplus)
    "net_consumption_kwh": 32.4,    // imported - exported
    "peak_power_w": 5200,
    "average_power_w": 1883,
    "estimated_cost_usd": 4.35
  },
  "hourly": [
    {
      "hour": "2025-11-19T00:00:00Z",
      "imported_kwh": 1.2,
      "exported_kwh": 0.0,
      "net_kwh": 1.2,
      "average_power_w": 1200
    }
    // ... 23 more hours
  ]
}
```

### 7. Frontend (Next.js)

**New Pages/Components**:

```
frontend/app/
├── dashboard/
│   ├── page.tsx                    # Dashboard overview
│   ├── realtime/
│   │   └── page.tsx                # Real-time power monitor
│   ├── history/
│   │   └── page.tsx                # Historical charts
│   └── devices/
│       ├── page.tsx                # Device management
│       └── [id]/page.tsx           # Device details
└── gateways/
    ├── page.tsx                    # Gateway management
    └── setup/
        └── page.tsx                # Gateway installation guide
```

**Real-time Updates** (WebSocket):
```typescript
// lib/websocket.ts
import { useEffect } from 'react';
import { useEnergyStore } from '@/lib/store';

export function useRealtimeMetrics(locationId: string) {
  const updateMetrics = useEnergyStore(state => state.updateMetrics);

  useEffect(() => {
    const ws = new WebSocket(`ws://localhost:8080/api/v1/ws/metrics?location=${locationId}`);

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      updateMetrics(data);
    };

    return () => ws.close();
  }, [locationId]);
}
```

## Grid Energy Measurement

### Hardware Setup

To measure grid intake, install a Shelly energy monitor at the **main electrical panel** where utility power enters:

```
Utility Meter → [Shelly EM/3EM] → Main Breaker Panel → Home Circuits
                      ↑
                 Measures here!
```

**Recommended Devices**:
- **Shelly EM**: Single-phase or split-phase (up to 2 circuits, 120A each)
- **Shelly 3EM**: Three-phase (commercial/industrial, 120A per phase)
- **Shelly Pro 3EM**: Professional 3-phase (higher accuracy, DIN rail mount)

### Installation

1. **Turn off main breaker** (safety first!)
2. Install current transformers (CTs) around the main incoming wires
3. Connect voltage reference to breaker panel
4. Mount Shelly device in panel or nearby
5. Connect to WiFi
6. Configure in gateway as `device_role: "grid_meter"`

### Data Interpretation

**Positive Power**: Importing from grid (normal consumption)
```json
{
  "power": 2500,           // Using 2.5 kW from grid
  "energy_imported": 1250  // Total imported today
}
```

**Negative Power**: Exporting to grid (solar surplus)
```json
{
  "power": -1500,          // Sending 1.5 kW to grid
  "energy_exported": 800   // Total exported today
}
```

**Net Consumption**:
```
Net = Imported - Exported
Cost = Net × Rate ($/kWh)
```

### Advanced: Solar + Battery Systems

If you have solar panels or batteries, install multiple meters:

```
Grid → [Meter 1: Grid]     → Main Panel
       [Meter 2: Solar]    → Solar Inverter → Main Panel
       [Meter 3: Battery]  → Battery Inverter → Main Panel
```

Calculate actual consumption:
```
Total Consumption = Grid Import + Solar Production + Battery Discharge - Grid Export
```

## Deployment Strategy

### Phase 1: Single Location Prototype
1. Deploy backend with TimescaleDB
2. Build and deploy gateway agent on Raspberry Pi
3. Connect 1-3 Shelly devices
4. Test data collection and frontend display

### Phase 2: Multi-Location Beta
1. Add MQTT broker (NATS/Mosquitto)
2. Deploy data processor service
3. Test with 3-5 locations
4. Add WebSocket real-time updates

### Phase 3: Production Scale
1. Containerize all services (Docker/Kubernetes)
2. Add load balancing for API
3. Set up monitoring (Prometheus/Grafana)
4. Implement gateway auto-provisioning
5. Add mobile app (optional)

## Security Considerations

1. **Gateway Authentication**: Use JWT tokens for gateway-to-cloud auth
2. **MQTT TLS**: Always use `mqtts://` (TLS encryption)
3. **API Rate Limiting**: Prevent gateway spam
4. **User Authorization**: Users can only see their own locations/devices
5. **Local Network**: Gateways should NOT expose any ports publicly

## Performance & Scalability

**Expected Load** (1000 locations, 3 devices each, 10s polling):
- 3000 devices × 6 metrics/min = 18,000 data points/min = 300/sec
- Message size: ~500 bytes/message
- Bandwidth: ~150 KB/sec = 12.96 GB/month

**Database Size** (3000 devices, 1 year, 10s interval):
- Raw: 3000 × 6 metrics/min × 60 min × 24 hr × 365 days = 9.46 billion rows
- With TimescaleDB compression (20:1): ~473 million rows, ~50-100 GB

**Scaling Guidelines**:
- **< 100 locations**: Single server can handle everything
- **100-1000 locations**: Separate MQTT broker, add DB replica
- **1000+ locations**: Kubernetes cluster, partitioned MQTT, read replicas

## Cost Estimation

**Hardware (per location)**:
- Raspberry Pi 4 (2GB): $35-45
- Shelly EM (grid meter): $50-60
- Shelly Plug (circuit meters): $15-20 each
- **Total**: ~$100-150/location

**Cloud (1000 locations)**:
- VM for MQTT broker: $20-40/month
- VM for backend API: $40-80/month
- TimescaleDB (managed): $100-200/month
- Bandwidth: $10-20/month
- **Total**: ~$170-340/month

## Next Steps

1. Review this architecture and confirm approach
2. Implement gateway agent (Go binary)
3. Extend backend with new endpoints
4. Set up TimescaleDB
5. Build frontend dashboard
6. Test with real Shelly devices

## References

- [Shelly API Documentation](https://shelly-api-docs.shelly.cloud/)
- [TimescaleDB Documentation](https://docs.timescale.com/)
- [NATS Documentation](https://docs.nats.io/)
- [MQTT Specification](https://mqtt.org/)

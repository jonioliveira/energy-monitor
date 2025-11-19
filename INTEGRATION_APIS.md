# External API Integration Guide

This document covers integration with Shelly Cloud API and E-Redes API as alternatives or complements to the local gateway agent approach.

## Overview

You have three options for collecting energy data:

1. **Gateway Agent** (Local) - Best for scale, real-time, privacy
2. **Shelly Cloud API** - Best for quick MVP, small deployments
3. **E-Redes API** - Grid consumption validation, billing reconciliation

**Recommended**: Start with option 2 (Shelly Cloud), add option 3 (E-Redes) for validation, migrate to option 1 (Gateway) when scaling.

## Option 1: Shelly Cloud API

### Authentication

Shelly Cloud uses **Server-to-Server (S2S) authentication** with API keys.

#### Step 1: Get API Credentials

1. Users log into [Shelly Cloud](https://control.shelly.cloud/)
2. Go to **User Settings** → **Authorization Cloud Key**
3. Generate API key and Auth Key
4. Users provide these to your application

#### Step 2: Store User Credentials

```sql
-- Add to existing users table or create new table
CREATE TABLE shelly_cloud_integrations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    auth_key TEXT NOT NULL,      -- User's Shelly auth key
    cloud_server TEXT NOT NULL,  -- Server URL (e.g., shelly-103-eu.shelly.cloud)
    is_active BOOLEAN DEFAULT true,
    last_sync TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(user_id)
);
```

### API Endpoints

**Base URL**: `https://{server-id}.shelly.cloud` (e.g., `https://shelly-103-eu.shelly.cloud`)

#### Get User Devices

```http
POST /device/list
Content-Type: application/x-www-form-urlencoded

auth_key={auth_key}
```

**Response**:
```json
{
  "isok": true,
  "data": {
    "devices": [
      {
        "id": "device123",
        "name": "Grid Meter",
        "type": "SHEM",  // Shelly EM
        "app": "ShellyEM",
        "online": true,
        "room": "Electrical Panel"
      }
    ]
  }
}
```

#### Get Device Status (Real-time)

```http
POST /device/status
Content-Type: application/x-www-form-urlencoded

auth_key={auth_key}&id={device_id}
```

**Response (Shelly EM)**:
```json
{
  "isok": true,
  "data": {
    "device_status": {
      "emeters": [
        {
          "power": 2350.5,        // Current power (W)
          "reactive": 120.3,      // Reactive power (VAR)
          "voltage": 230.1,       // Voltage (V)
          "is_valid": true,
          "total": 12458.9,       // Total energy (Wh)
          "total_returned": 245.3 // Energy returned to grid (Wh)
        }
      ],
      "_updated": "2025-11-19T10:30:00Z"
    }
  }
}
```

#### Get Historical Data

```http
POST /statistics/consumption
Content-Type: application/x-www-form-urlencoded

auth_key={auth_key}&id={device_id}&channel=0&date_range=day
```

**Response**:
```json
{
  "isok": true,
  "data": {
    "history": [
      {
        "datetime": "2025-11-19T00:00:00Z",
        "consumption": 1250.5  // Wh for this hour
      }
    ]
  }
}
```

### Go Implementation

```go
// internal/domain/shelly_cloud.go
package domain

import "time"

type ShellyCloudIntegration struct {
    ID          string    `json:"id"`
    UserID      string    `json:"user_id"`
    AuthKey     string    `json:"auth_key"`
    CloudServer string    `json:"cloud_server"`
    IsActive    bool      `json:"is_active"`
    LastSync    time.Time `json:"last_sync"`
}

type ShellyDevice struct {
    ID     string `json:"id"`
    Name   string `json:"name"`
    Type   string `json:"type"`
    Online bool   `json:"online"`
}

type ShellyEMStatus struct {
    Power         float64   `json:"power"`
    Voltage       float64   `json:"voltage"`
    Current       float64   `json:"current"`
    Total         float64   `json:"total"`
    TotalReturned float64   `json:"total_returned"`
    UpdatedAt     time.Time `json:"updated_at"`
}
```

```go
// internal/service/shelly_cloud_service.go
package service

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "time"
)

type ShellyCloudService struct {
    httpClient *http.Client
}

func NewShellyCloudService() *ShellyCloudService {
    return &ShellyCloudService{
        httpClient: &http.Client{Timeout: 10 * time.Second},
    }
}

func (s *ShellyCloudService) GetDevices(authKey, server string) ([]domain.ShellyDevice, error) {
    apiURL := fmt.Sprintf("https://%s/device/list", server)

    data := url.Values{}
    data.Set("auth_key", authKey)

    resp, err := s.httpClient.Post(apiURL, "application/x-www-form-urlencoded",
        bytes.NewBufferString(data.Encode()))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result struct {
        IsOK bool `json:"isok"`
        Data struct {
            Devices []domain.ShellyDevice `json:"devices"`
        } `json:"data"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    if !result.IsOK {
        return nil, fmt.Errorf("shelly API error")
    }

    return result.Data.Devices, nil
}

func (s *ShellyCloudService) GetDeviceStatus(authKey, server, deviceID string) (*domain.ShellyEMStatus, error) {
    apiURL := fmt.Sprintf("https://%s/device/status", server)

    data := url.Values{}
    data.Set("auth_key", authKey)
    data.Set("id", deviceID)

    resp, err := s.httpClient.Post(apiURL, "application/x-www-form-urlencoded",
        bytes.NewBufferString(data.Encode()))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result struct {
        IsOK bool `json:"isok"`
        Data struct {
            DeviceStatus struct {
                Emeters []struct {
                    Power         float64 `json:"power"`
                    Voltage       float64 `json:"voltage"`
                    Total         float64 `json:"total"`
                    TotalReturned float64 `json:"total_returned"`
                } `json:"emeters"`
                Updated string `json:"_updated"`
            } `json:"device_status"`
        } `json:"data"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }

    if !result.IsOK || len(result.Data.DeviceStatus.Emeters) == 0 {
        return nil, fmt.Errorf("no emeter data")
    }

    emeter := result.Data.DeviceStatus.Emeters[0]
    updatedAt, _ := time.Parse(time.RFC3339, result.Data.DeviceStatus.Updated)

    return &domain.ShellyEMStatus{
        Power:         emeter.Power,
        Voltage:       emeter.Voltage,
        Current:       emeter.Power / emeter.Voltage, // Calculate current
        Total:         emeter.Total,
        TotalReturned: emeter.TotalReturned,
        UpdatedAt:     updatedAt,
    }, nil
}
```

### Polling Strategy

Since Shelly Cloud doesn't support webhooks/push notifications, you need to poll:

```go
// Background job to poll Shelly Cloud devices
func (s *ShellyCloudService) StartPolling(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval) // e.g., 1 minute
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            s.pollAllDevices()
        }
    }
}

func (s *ShellyCloudService) pollAllDevices() {
    // 1. Get all active Shelly Cloud integrations
    integrations := s.repo.GetActiveIntegrations()

    for _, integration := range integrations {
        // 2. Get user's devices
        devices, err := s.GetDevices(integration.AuthKey, integration.CloudServer)
        if err != nil {
            continue
        }

        // 3. Poll each device
        for _, device := range devices {
            status, err := s.GetDeviceStatus(integration.AuthKey, integration.CloudServer, device.ID)
            if err != nil {
                continue
            }

            // 4. Store in TimescaleDB
            s.storeMetric(integration.UserID, device.ID, status)
        }

        // 5. Update last sync time
        s.repo.UpdateLastSync(integration.ID, time.Now())
    }
}
```

### Rate Limits

Shelly Cloud has rate limits (exact limits not publicly documented):
- **Recommended polling interval**: 60 seconds minimum
- **Burst protection**: Don't poll all devices simultaneously
- **Backoff**: Implement exponential backoff on errors

```go
// Spread device polling over the interval
func (s *ShellyCloudService) pollWithJitter(devices []domain.ShellyDevice, interval time.Duration) {
    jitter := interval / time.Duration(len(devices))

    for i, device := range devices {
        time.Sleep(time.Duration(i) * jitter)
        s.pollDevice(device)
    }
}
```

## Option 2: E-Redes API

E-Redes is the Portuguese Distribution System Operator (DSO) for electricity.

### Authentication (OAuth 2.0)

E-Redes uses OAuth 2.0 with user consent.

#### Step 1: Register Your Application

Contact E-Redes to get:
- `client_id`
- `client_secret`
- Redirect URI whitelist

#### Step 2: OAuth Flow

```go
// 1. Redirect user to E-Redes authorization
func (h *ERedesHandler) InitiateOAuth(w http.ResponseWriter, r *http.Request) {
    state := generateRandomState() // CSRF protection

    authURL := fmt.Sprintf(
        "https://api.e-redes.pt/oauth/authorize?client_id=%s&redirect_uri=%s&response_type=code&state=%s",
        h.clientID,
        url.QueryEscape(h.redirectURI),
        state,
    )

    // Store state in session
    session.Set("eredes_state", state)

    http.Redirect(w, r, authURL, http.StatusFound)
}

// 2. Handle callback
func (h *ERedesHandler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
    code := r.URL.Query().Get("code")
    state := r.URL.Query().Get("state")

    // Validate state (CSRF protection)
    if state != session.Get("eredes_state") {
        http.Error(w, "Invalid state", http.StatusBadRequest)
        return
    }

    // 3. Exchange code for access token
    token, err := h.exchangeCodeForToken(code)
    if err != nil {
        http.Error(w, "Token exchange failed", http.StatusInternalServerError)
        return
    }

    // 4. Store token for user
    h.storeUserToken(currentUserID, token)

    http.Redirect(w, r, "/dashboard", http.StatusFound)
}

func (h *ERedesHandler) exchangeCodeForToken(code string) (*OAuth2Token, error) {
    data := url.Values{}
    data.Set("grant_type", "authorization_code")
    data.Set("code", code)
    data.Set("redirect_uri", h.redirectURI)
    data.Set("client_id", h.clientID)
    data.Set("client_secret", h.clientSecret)

    resp, err := http.Post("https://api.e-redes.pt/oauth/token",
        "application/x-www-form-urlencoded",
        bytes.NewBufferString(data.Encode()))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var token OAuth2Token
    json.NewDecoder(resp.Body).Decode(&token)
    return &token, nil
}
```

### API Endpoints

**Base URL**: `https://api.e-redes.pt/v1`

#### Get Consumption Data

```http
GET /consumption/daily?from=2025-11-01&to=2025-11-30
Authorization: Bearer {access_token}
```

**Response**:
```json
{
  "cpe": "PT0002000000001234",  // Contract Point ID
  "data": [
    {
      "date": "2025-11-19",
      "consumption_kwh": 15.2,
      "injection_kwh": 3.5,      // Solar export
      "period": "daily"
    }
  ]
}
```

#### Get 15-minute Intervals (if available)

```http
GET /consumption/quarter-hourly?from=2025-11-19T00:00:00Z&to=2025-11-19T23:59:59Z
Authorization: Bearer {access_token}
```

**Response**:
```json
{
  "cpe": "PT0002000000001234",
  "data": [
    {
      "timestamp": "2025-11-19T00:00:00Z",
      "consumption_kwh": 0.35,
      "injection_kwh": 0.0
    },
    {
      "timestamp": "2025-11-19T00:15:00Z",
      "consumption_kwh": 0.42,
      "injection_kwh": 0.0
    }
  ]
}
```

### Go Implementation

```go
// internal/domain/eredes.go
package domain

type ERedesIntegration struct {
    ID           string    `json:"id"`
    UserID       string    `json:"user_id"`
    CPE          string    `json:"cpe"`           // Contract Point ID
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    ExpiresAt    time.Time `json:"expires_at"`
    IsActive     bool      `json:"is_active"`
}

type ERedesConsumption struct {
    Date           string  `json:"date"`
    ConsumptionKWh float64 `json:"consumption_kwh"`
    InjectionKWh   float64 `json:"injection_kwh"`
}
```

```go
// internal/service/eredes_service.go
package service

func (s *ERedesService) GetDailyConsumption(accessToken, from, to string) ([]domain.ERedesConsumption, error) {
    apiURL := fmt.Sprintf("https://api.e-redes.pt/v1/consumption/daily?from=%s&to=%s", from, to)

    req, _ := http.NewRequest("GET", apiURL, nil)
    req.Header.Set("Authorization", "Bearer "+accessToken)

    resp, err := s.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode == 401 {
        // Token expired, need to refresh
        return nil, ErrTokenExpired
    }

    var result struct {
        Data []domain.ERedesConsumption `json:"data"`
    }
    json.NewDecoder(resp.Body).Decode(&result)

    return result.Data, nil
}
```

### Use Cases for E-Redes

1. **Validation**: Compare Shelly measurements vs actual billed consumption
2. **Historical backfill**: Get data before Shelly installation
3. **Billing reconciliation**: Show users their utility bills vs real-time monitoring
4. **Grid export tracking**: Confirm solar export earnings

### Data Sync Strategy

```go
// Sync E-Redes data daily (not real-time)
func (s *ERedesService) DailySync() {
    // Run at 2 AM daily
    integrations := s.repo.GetActiveERedesIntegrations()

    for _, integration := range integrations {
        // Get yesterday's data (E-Redes has 1-2 day lag)
        yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

        consumption, err := s.GetDailyConsumption(
            integration.AccessToken,
            yesterday,
            yesterday,
        )
        if err != nil {
            continue
        }

        // Store in separate table for validation
        s.storeERedesData(integration.UserID, consumption)
    }
}
```

## Hybrid Architecture

Combine all three approaches:

```go
// Data collection orchestrator
type EnergyDataCollector struct {
    gatewayService    *GatewayService      // Real-time (5-60s)
    shellyCloudService *ShellyCloudService  // Near real-time (1-5min)
    eredesService     *ERedesService       // Daily validation
}

func (c *EnergyDataCollector) CollectData(ctx context.Context) {
    // 1. Gateway agents push data via MQTT (handled separately)

    // 2. Poll Shelly Cloud every 1 minute
    go c.shellyCloudService.StartPolling(ctx, 1*time.Minute)

    // 3. Sync E-Redes daily at 2 AM
    go c.scheduleDaily(ctx, 2, 0, c.eredesService.DailySync)
}
```

### Database Schema (Add to existing)

```sql
-- E-Redes integrations
CREATE TABLE eredes_integrations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    cpe VARCHAR(50) NOT NULL,          -- Contract Point ID
    access_token TEXT NOT NULL,
    refresh_token TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN DEFAULT true,
    last_sync TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(user_id)
);

-- E-Redes consumption (for validation)
CREATE TABLE eredes_consumption (
    time TIMESTAMPTZ NOT NULL,
    user_id UUID REFERENCES users(id),
    cpe VARCHAR(50) NOT NULL,
    consumption_kwh DOUBLE PRECISION NOT NULL,
    injection_kwh DOUBLE PRECISION DEFAULT 0,
    period VARCHAR(20) NOT NULL,  -- 'daily', 'quarter-hourly'
    created_at TIMESTAMPTZ DEFAULT NOW()
);

SELECT create_hypertable('eredes_consumption', 'time');
CREATE INDEX idx_eredes_user ON eredes_consumption (user_id, time DESC);
```

## Recommendations

### For MVP (Quick Start):
1. **Use Shelly Cloud API only**
   - Fastest to implement (1-2 days)
   - No hardware costs
   - Good for 1-50 locations

### For Production (Scale):
1. **Start with Shelly Cloud API**
2. **Add E-Redes for validation** (Portugal-specific)
3. **Migrate to Gateway Agent** when:
   - You have >50 locations
   - Users need <30s updates
   - Shelly Cloud rate limits are hit
   - Users demand privacy/offline operation

### Best of Both Worlds:
Allow users to choose their integration method:

```typescript
// Frontend: Let users pick
enum IntegrationMethod {
  SHELLY_CLOUD = 'shelly_cloud',   // Easy, cloud-based
  LOCAL_GATEWAY = 'local_gateway',  // Advanced, local
  EREDES = 'eredes'                 // Validation only
}
```

## API Rate Limit Management

```go
// Rate limiter for external APIs
type APIRateLimiter struct {
    shellyLimiter *rate.Limiter  // e.g., 100 req/min
    eredesLimiter *rate.Limiter  // e.g., 1000 req/hour
}

func (l *APIRateLimiter) WaitForShelly(ctx context.Context) error {
    return l.shellyLimiter.Wait(ctx)
}
```

## Cost Comparison

| Method | Setup Cost | Monthly Cost (100 locations) | Real-time |
|--------|-----------|------------------------------|-----------|
| Gateway Agent | $3,500 (35×$100) | ~$200 (cloud infra) | ✅ Yes |
| Shelly Cloud | $0 | $0-500 (depending on API tier) | ⚠️ Limited |
| E-Redes | $0 | $0 | ❌ No (daily) |

## Next Steps

Would you like me to:

1. **Implement Shelly Cloud integration** in your Go backend?
2. **Add E-Redes OAuth flow** for Portuguese users?
3. **Build a comparison dashboard** showing Shelly vs E-Redes data?
4. **Create user settings page** to configure integrations?

Let me know which approach you'd like to start with!

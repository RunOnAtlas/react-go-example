# Atlas + Go Backend Integration Example

A full-stack example demonstrating how to integrate **Atlas** (feature flags & usage-based billing) with a **Go backend** using Atlas as a sidecar service.

## What This Example Shows

✅ **Atlas as a Sidecar**: Run Atlas service alongside Go backend  
✅ **Feature-Gated Endpoints**: Protect API endpoints with feature flags  
✅ **Usage Metering**: Automatically report API usage to Atlas  
✅ **Clerk + Atlas**: Map Clerk user IDs to Atlas customer IDs  
✅ **React Integration**: Use Atlas React SDK with Go backend proxy

## Architecture

```
┌──────────────┐
│   React      │  @runonatlas/react hooks and components
│   Frontend   │
│  Port 5173   │
└──────┬───────┘
       │ HTTP + JWT
       ▼
┌──────────────┐       ┌─────────────────┐
│      Go      │◄─────►│  Atlas Service  │
│   Backend    │ HTTP  │   (Sidecar)     │
│  Port 9876   │       │   Port 9875     │
└──────────────┘       └─────────────────┘
  • Clerk JWT Auth           • Feature Checks
  • Feature Middleware       • Usage Tracking
  • Atlas Proxy              • Subscription Mgmt
```

## Quick Start

### Prerequisites

- Go 1.24+
- Node.js 20+
- npm
- Make

### 1. Setup Environment Variables

**Atlas Service:**

```bash
cd atlas-service
cp .env.example .env
```

Edit `atlas-service/.env` with your Atlas API key:

```bash
ATLAS_API_KEY=your_atlas_api_key_here
```

Get your Atlas API key from [Atlas Dashboard](https://atlas.runonatlas.com).

**Go Backend:**

```bash
cd ../go-project
cp configs/.env.example .env
```

Edit `go-project/.env` with your Clerk credentials:

```bash
# Server Configuration
PORT=9876

# Clerk Authentication Configuration
CLERK_SECRET_KEY=sk_test_your_secret_key_here
CLERK_PUBLISHABLE_KEY=pk_test_your_publishable_key_here

# Atlas Service Configuration
ATLAS_SERVICE_URL=http://localhost:9875
```

**React Frontend:**

```bash
cd ../react-frontend
cp .env.example .env
```

Edit `react-frontend/.env` with your Clerk publishable key:

```bash
VITE_CLERK_PUBLISHABLE_KEY=pk_test_your_publishable_key_here
```

Use the same Clerk publishable key as the Go backend.

### 2. Install Dependencies

Return to project root and install dependencies for all services:

```bash
cd ..  # from react-frontend back to project root
make install
```

This will install dependencies for Atlas service, Go backend, and React frontend.

### 3. Run All Services

```bash
make dev
```

This runs all services in the foreground. Press `Ctrl+C` to stop all services.

## Service URLs

- **Frontend**: http://localhost:5173
- **Go Backend**: http://localhost:9876
- **Atlas Service**: http://localhost:9875

## Available Commands

| Command         | Description                           |
| --------------- | ------------------------------------- |
| `make help`     | Show all available commands           |
| `make install`  | Install dependencies for all services |
| `make dev`      | Run all services (foreground)         |
| `make start`    | Start all services (background)       |
| `make stop`     | Stop all background services          |
| `make atlas`    | Run atlas-service only                |
| `make backend`  | Run go-backend only                   |
| `make frontend` | Run react-frontend only               |
| `make clean`    | Clean all build artifacts             |
| `make all`      | Install and start all services        |

## Project Structure

```
.
├── atlas-service/              # 🔵 Atlas Sidecar Service
│   ├── src/index.ts            # Atlas Express client setup
│   └── package.json            # @runonatlas/express SDK
│
├── go-project/                 # 🔵 Go Backend (Main Service)
│   ├── cmd/server/
│   │   └── main.go             # Entry point
│   ├── internal/app/
│   │   ├── atlas.go            # 🌟 Atlas integration logic
│   │   │                       #    - FeatureProtectMiddleware
│   │   │                       #    - checkFeatureAccess
│   │   │                       #    - reportFeaturesEvents
│   │   ├── middleware.go       # Clerk authentication & CORS
│   │   ├── router.go           # Routes & Atlas proxy
│   │   ├── handlers.go         # Business logic handlers
│   │   ├── config.go           # Configuration
│   │   └── models.go           # Data models
│   └── Makefile
│
├── react-frontend/             # 🔵 React Frontend
│   ├── src/
│   │   ├── routes/             # Route components (customer-portal, pricing, feature gating)
│   │   └── atlas.tsx           # 🌟 Atlas React SDK integration
│   └── package.json            # @runonatlas/react SDK
│
├── Makefile                    # Main orchestration
└── README.md
```

### Key Files for Atlas Integration

| File                                | Purpose                                                   |
| ----------------------------------- | --------------------------------------------------------- |
| `go-project/internal/app/atlas.go`  | Core Atlas integration - feature checks & usage reporting |
| `go-project/internal/app/router.go` | Atlas API proxy & feature-protected routes                |
| `atlas-service/src/index.ts`        | Atlas service sidecar configuration                       |
| `react-frontend/src/atlas.tsx`      | Frontend Atlas hooks usage                                |

## How It Works

### 1. User Authentication (Clerk)

```
User logs in → Clerk issues JWT → Frontend includes JWT in requests
```

### 2. Feature Gating (Atlas)

```go
// Go Backend checks features before allowing access
FeatureProtectMiddleware([]string{"standard-api-calls"})
  ↓
Extract customer ID from Clerk JWT
  ↓
Call Atlas: GET /atlas-api/features with X-Customer-Id header
  ↓
Check if "standard-api-calls" is allowed
  ↓
✅ Allow request OR ❌ Return 403 Forbidden
```

### 3. Usage Reporting (Atlas)

```go
// After successful request, report usage to Atlas
go reportFeaturesEvents(atlasURL, customerID, []string{"standard-api-calls"}, 1)
  ↓
POST /atlas-api/features/events
  ↓
Atlas queues event for billing and analytics
```

### 4. Frontend Integration (via Proxy)

```tsx
// React frontend uses Atlas hooks which call through the Go proxy
const { features, loading } = useCustomerFeatures();
if (features["standard-api-calls"]?.allowed) {
  // Show feature UI
}
```

The React frontend calls `GET /atlas-api/features` → Go backend proxies to Atlas → injects `X-Customer-Id` from JWT.

## Features by Service

### 🔵 Go Backend (`go-project/`)

**Atlas Integration:**

- ✅ `FeatureProtectMiddleware` - Protect endpoints with feature flags
- ✅ Automatic usage event reporting to Atlas
- ✅ Clerk JWT → Atlas customer ID mapping
- ✅ Atlas API proxy for frontend requests

**Other Features:**

- ✅ Clerk JWT authentication
- ✅ CORS middleware for local development
- ✅ Caption generation API (example protected endpoint)

**API Endpoints:**
| Endpoint | Auth | Features Required | Description |
|----------|------|-------------------|-------------|
| `GET /health` | ❌ Public | None | Health check |
| `* /atlas-api/*` | ✅ Clerk JWT | None | **Proxy to Atlas service** - Forwards requests to Atlas, injects `X-Customer-Id` from JWT |
| `POST /api/captions` | ✅ Clerk JWT | `standard-api-calls` | Generate captions (feature-protected) |

### 🔵 Atlas Service (`atlas-service/`)

**Sidecar Service** running `@runonatlas/express`:

- ✅ Feature flag management per customer
- ✅ Subscription & entitlement checks
- ✅ Usage-based billing metering
- ✅ Real-time feature updates

**Endpoints Provided:**

- `GET /atlas-api/features` - Get customer's enabled features
- `POST /atlas-api/features/events` - Report feature usage
- `GET /atlas-api/status` - Service health check

### 🔵 React Frontend (`react-frontend/`)

**Atlas Integration:**

- ✅ `@runonatlas/react` hooks (`useCustomerFeatures`)
- ✅ Pricing Page
- ✅ Customer Portal
- ✅ Usage / Credit Widgets
- ✅ Feature-gated UI components
- ✅ Real-time feature availability

**UI Components:**

- ✅ Login/logout with Clerk
- ✅ Caption generator (feature-gated)
- ✅ Feature availability indicators
- ✅ TailwindCSS styling

## Development Workflow

1. **Start all services**: `make dev`
2. **Open frontend**: http://localhost:5173
3. **Sign in with Clerk**
4. **Generate captions** (if feature is enabled)

## Atlas Integration - Technical Details

### Core Functions

#### `FeatureProtectMiddleware(featureIDs []string)`

Middleware that protects HTTP endpoints by checking feature access.

**Behavior:**

1. Extracts customer ID from Clerk JWT claims (`claims.Subject`)
2. Calls `checkFeatureAccess()` to verify all features are enabled
3. If allowed: continues to handler + reports usage asynchronously
4. If denied: returns `403 Forbidden`

**Example:**

```go
featureProtect := FeatureProtectMiddleware([]string{"standard-api-calls"})
http.HandleFunc("/api/endpoint", corsMiddleware(authMiddleware(featureProtect(handler))))
```

#### `checkFeatureAccess(customerID string, featureIDs []string)`

Calls Atlas service to verify if features are enabled for a customer.

**Returns:**

- `allowed` (bool) - true if ALL features are enabled
- `deniedFeatures` ([]string) - list of feature IDs that are not enabled
- `error` - any error that occurred

#### `reportFeaturesEvents(customerID string, featureIDs []string, quantity int)`

Reports feature usage to Atlas for metering and billing. Called asynchronously via goroutine.

#### `createAtlasProxy()`

Creates a reverse HTTP proxy that forwards frontend requests to the Atlas service.

**What it does:**

1. **Proxies `/atlas-api/*` requests** - Any request to `http://localhost:9876/atlas-api/*` gets forwarded to `http://localhost:9875/atlas-api/*`
2. **Injects `X-Customer-Id` header** - Extracts customer ID from authenticated Clerk JWT and adds it to the request
3. **Handles CORS** - Allows React frontend to make cross-origin requests
4. **Preserves paths** - Keeps the original request path intact when forwarding

**Why it's needed:**

The React frontend needs to call Atlas APIs (like `GET /atlas-api/features` for the `useCustomerFeatures()` hook), but the authentication
needs to be done through the main application.

The Go backend proxy solves this by:

- ✅ Running on same origin as backend (no CORS issues)
- ✅ Using Clerk auth middleware to validate JWT
- ✅ Extracting customer ID from Clerk claims and injecting it

**Example flow:**

```
Frontend                    Go Backend                   Atlas Service
   |                             |                              |
   | GET /atlas-api/features     |                              |
   | Authorization: Bearer JWT   |                              |
   |----------------------------->|                              |
   |                             | 1. Validates Clerk JWT       |
   |                             | 2. Extracts customerID       |
   |                             |    from claims.Subject       |
   |                             |                              |
   |                             | GET /atlas-api/features      |
   |                             | X-Customer-Id: user_123      |
   |                             |----------------------------->|
   |                             |                              |
   |                             |      Features response       |
   |                             |<-----------------------------|
   |                             |                              |
   |     Features response       |                              |
   |<----------------------------|                              |
```

This pattern keeps your Atlas service URL internal and ensures all requests are properly authenticated.

### Implementation Patterns

**Single Feature Check:**

```go
FeatureProtectMiddleware([]string{"standard-api-calls"})
```

**Multiple Features (AND logic):**

```go
// Customer must have ALL features
FeatureProtectMiddleware([]string{"feature-a", "feature-b"})
```

**Tiered Access:**

```go
// Free tier
freeProtect := FeatureProtectMiddleware([]string{"basic-api"})

// Premium tier
premiumProtect := FeatureProtectMiddleware([]string{"premium-api", "advanced-features"})
```

### Atlas API Reference

#### GET /atlas-api/features

Returns all features available to a customer.

```http
GET /atlas-api/features HTTP/1.1
X-Customer-Id: user_abc123
```

#### POST /atlas-api/features/events

Report feature usage / credit events for metering.

```http
POST /atlas-api/features/events HTTP/1.1
X-Customer-Id: user_abc123
Content-Type: application/json

{
  "features": ["standard-api-calls"],
  "quantity": 1
}
```

**Response:** `202 Accepted`

### Complete Request Flow

```
1. Client → Go Backend
   POST /api/captions
   Authorization: Bearer {clerk_jwt}

2. ClerkAuthMiddleware
   ├─ Validates JWT
   └─ Extracts customerID from claims.Subject

3. FeatureProtectMiddleware
   ├─ GET http://localhost:9875/atlas-api/features
   │  X-Customer-Id: user_123
   ├─ Checks if "standard-api-calls" is allowed
   └─ If yes → continue, if no → 403

4. Handler Executes
   └─ Generates captions

5. Response to Client

6. Async: reportFeaturesEvents()
   └─ POST http://localhost:9875/atlas-api/features/events
      X-Customer-Id: user_123
      {"features": ["standard-api-calls"], "quantity": 1}
```

## Key Concepts

**Sidecar Pattern**  
Atlas runs as a separate service that your Go backend communicates with via HTTP. This provides:

- Language independence (TypeScript SDK works with any backend)
- Separation of concerns (feature logic isolated from business logic)
- Easy updates (update Atlas without touching Go code)
- Consistent API across multiple backend services

**Feature Middleware**  
The `FeatureProtectMiddleware` checks Atlas before allowing requests to reach your handlers:

```go
featureProtect := FeatureProtectMiddleware([]string{"standard-api-calls"})
http.HandleFunc("/api/endpoint", authMiddleware(featureProtect(handler)))
```

If a feature is disabled, the request is rejected with `403 Forbidden`.

**Usage Reporting**  
After successful requests, usage events are reported to Atlas asynchronously (in a goroutine):

```go
go reportFeaturesEvents(customerID, []string{"standard-api-calls"}, 1)
```

This doesn't block HTTP responses and enables usage-based billing.

**Customer ID Mapping**  
Clerk's user ID (`claims.Subject`) becomes Atlas's customer ID:

```go
customerID := claims.Subject  // Extracted from Clerk JWT
```

This creates a seamless link between authentication and feature access.

## Resources

- **Atlas Documentation**: https://docs.runonatlas.com
- **Go Backend Code**: [`go-project/internal/app/atlas.go`](./go-project/internal/app/atlas.go)
- **React Frontend Code**:
  - [`react-frontend/src/atlas.tsx`](./react-frontend/src/atlas.tsx)
  - [`react-frontend/src/routes/index.tsx`](./react-frontend/src/routes/index.tsx)
  - [`react-frontend/src/routes/customer-portal.tsx`](./react-frontend/src/routes/customer-portal.tsx)
  - [`react-frontend/src/routes/pricing.tsx`](./react-frontend/src/routes/pricing.tsx)

## License

MIT

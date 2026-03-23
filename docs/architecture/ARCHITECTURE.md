# Linker — System Architecture

## Overview

Linker is a mobile-first networking platform for in-person events using NFC wristbands. The system follows an **Event-Driven Architecture (EDA)** with microservices, designed for real-time processing, horizontal scalability, and eventual consistency.

---

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              CLIENTS                                        │
│                                                                             │
│   ┌──────────────┐          ┌──────────────┐          ┌──────────────┐     │
│   │  Mobile App   │          │ Web Dashboard │          │  Admin Panel  │     │
│   │  (Flutter)    │          │  (Next.js)    │          │  (Next.js)    │     │
│   │  iOS/Android  │          │  Organizers   │          │  Internal     │     │
│   └──────┬───────┘          └──────┬───────┘          └──────┬───────┘     │
│          │                         │                         │              │
│          │  REST/WebSocket         │  REST/WebSocket         │  REST        │
└──────────┼─────────────────────────┼─────────────────────────┼──────────────┘
           │                         │                         │
           ▼                         ▼                         ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                          EDGE LAYER                                         │
│                                                                             │
│   ┌─────────────────────────────────────────────────────────────────────┐   │
│   │                        API Gateway (Kong)                           │   │
│   │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────────┐   │   │
│   │  │ JWT Auth  │  │Rate Limit│  │ Routing  │  │ Request Validation│   │   │
│   │  └──────────┘  └──────────┘  └──────────┘  └──────────────────┘   │   │
│   └─────────────────────────────┬───────────────────────────────────────┘   │
│                                 │                                           │
│   ┌─────────────────────────────┴───────────────────────────────────────┐   │
│   │                    WebSocket Gateway (Dedicated)                     │   │
│   │              Real-time push to mobile & dashboard                   │   │
│   └─────────────────────────────┬───────────────────────────────────────┘   │
└─────────────────────────────────┼───────────────────────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                        SERVICE LAYER                                        │
│                                                                             │
│   ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐             │
│   │   User     │ │   Event    │ │  Bracelet  │ │ Connection │             │
│   │  Service   │ │  Service   │ │  Service   │ │  Service   │             │
│   │            │ │            │ │            │ │            │             │
│   │ Go / Fiber │ │ Go / Fiber │ │ Go / Fiber │ │ Go / Fiber │             │
│   └─────┬──────┘ └─────┬──────┘ └─────┬──────┘ └─────┬──────┘             │
│         │               │               │               │                   │
│         │    ┌──────────┴───────────────┴───────────────┘                   │
│         │    │                                                               │
│         ▼    ▼                                                               │
│   ┌─────────────────────────────────────────────────────────────────────┐   │
│   │                    Event Broker (Apache Kafka)                       │   │
│   │                                                                     │   │
│   │  Topics:                                                            │   │
│   │  ┌──────────────┐ ┌──────────────┐ ┌──────────────────────┐        │   │
│   │  │ user.events  │ │bracelet.events│ │ connection.events    │        │   │
│   │  └──────────────┘ └──────────────┘ └──────────────────────┘        │   │
│   │  ┌──────────────┐ ┌──────────────┐                                 │   │
│   │  │ event.events │ │  nfc.events  │                                 │   │
│   │  └──────────────┘ └──────────────┘                                 │   │
│   └─────────────────────────────┬───────────────────────────────────────┘   │
│                                 │                                           │
│                                 ▼                                           │
│   ┌────────────────┐  ┌────────────────┐  ┌────────────────────┐           │
│   │   Notification  │  │   Analytics    │  │   Projection       │           │
│   │    Service      │  │    Service     │  │    Builder          │           │
│   │                 │  │                │  │                    │           │
│   │  Push/WebSocket │  │  ClickHouse    │  │  Read Models       │           │
│   └────────────────┘  └────────────────┘  └────────────────────┘           │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                         DATA LAYER                                          │
│                                                                             │
│   ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│   │  PostgreSQL   │  │    Redis     │  │  ClickHouse  │  │     S3       │  │
│   │  (Primary DB) │  │   (Cache +   │  │ (Analytics)  │  │  (Exports)   │  │
│   │              │  │   Sessions)  │  │              │  │              │  │
│   └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘  │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                       OBSERVABILITY                                         │
│                                                                             │
│   ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│   │  OpenTelemetry│  │   Grafana    │  │    Loki      │  │  Prometheus  │  │
│   │  (Tracing)   │  │ (Dashboards) │  │  (Logging)   │  │  (Metrics)   │  │
│   └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘  │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Event Flow — NFC Connection Sequence

```
 User A (Scanner)          Mobile App           API Gateway          Kafka             Bracelet Svc        Connection Svc        User B (Scanned)
      │                       │                      │                  │                    │                    │                      │
      │  Tap NFC wristband    │                      │                  │                    │                    │                      │
      ├──────────────────────►│                      │                  │                    │                    │                      │
      │                       │  POST /nfc/scan      │                  │                    │                    │                      │
      │                       │  {bracelet_id,        │                  │                    │                    │                      │
      │                       │   scanner_user_id}   │                  │                    │                    │                      │
      │                       ├─────────────────────►│                  │                    │                    │                      │
      │                       │                      │  Validate JWT    │                    │                    │                      │
      │                       │                      │  Rate limit      │                    │                    │                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │  NFCScanned      │                    │                    │                      │
      │                       │                      ├─────────────────►│                    │                    │                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │  202 Accepted        │                  │  NFCScanned        │                    │                      │
      │                       │◄─────────────────────┤                  ├───────────────────►│                    │                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │                    │  Resolve            │                      │
      │                       │                      │                  │                    │  bracelet→user_b    │                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │  ConnectionRequested│                    │                      │
      │                       │                      │                  │◄───────────────────┤                    │                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │  ConnectionRequested│                    │                      │
      │                       │                      │                  ├────────────────────┼───────────────────►│                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │                    │                    │  Push notification    │
      │                       │                      │                  │                    │                    ├─────────────────────►│
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │                    │                    │  Accept connection    │
      │                       │                      │                  │                    │                    │◄─────────────────────┤
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │  ConnectionAccepted │                    │                      │
      │                       │                      │                  │◄───────────────────┼────────────────────┤                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │  ConnectionAccepted │                    │                      │
      │                       │                      │                  ├───────────────────►│                    │                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │                    │  Create connection  │                      │
      │                       │                      │                  │                    │  (deduplicated)     │                      │
      │                       │                      │                  │                    │                    │                      │
      │                       │                      │                  │  ConnectionCreated  │                    │                      │
      │                       │                      │                  │◄───────────────────┤                    │                      │
      │                       │                      │                  │                    │                    │                      │
      │  Connection confirmed │                      │                  │                    │                    │  Connection confirmed │
      │◄──────────────────────┤                      │                  │                    │                    ├─────────────────────►│
      │                       │                      │                  │                    │                    │                      │
```

---

## Service Responsibilities

### User Service
| Aspect | Detail |
|--------|--------|
| **Owns** | User profiles, social links, preferences |
| **Publishes** | `UserRegistered`, `UserUpdated`, `UserDeleted` |
| **Consumes** | — |
| **Database** | PostgreSQL (schema: `users`) |
| **Cache** | Redis (user profile lookups, 5min TTL) |

**Key endpoints:**
```
POST   /api/v1/users           — Register user
GET    /api/v1/users/:id       — Get user profile
PATCH  /api/v1/users/:id       — Update profile
GET    /api/v1/users/:id/social — Get social links
```

### Event Service
| Aspect | Detail |
|--------|--------|
| **Owns** | Events, participants, check-ins |
| **Publishes** | `EventCreated`, `ParticipantJoined`, `ParticipantLeft` |
| **Consumes** | `UserRegistered` (to validate participants) |
| **Database** | PostgreSQL (schema: `events`) |

**Key endpoints:**
```
POST   /api/v1/events              — Create event (organizer)
GET    /api/v1/events/:id          — Get event details
POST   /api/v1/events/:id/join     — Join event
GET    /api/v1/events/:id/participants — List participants
```

### Bracelet Service
| Aspect | Detail |
|--------|--------|
| **Owns** | Bracelet-to-user mappings, OTP validation |
| **Publishes** | `BraceletLinked`, `BraceletUnlinked` |
| **Consumes** | `NFCScanned` (resolves bracelet → user, publishes `ConnectionRequested`) |
| **Database** | PostgreSQL (schema: `bracelets`) |
| **Cache** | Redis (bracelet→user mapping, hot path) |

**Key endpoints:**
```
POST   /api/v1/bracelets/link      — Link bracelet via OTP
DELETE /api/v1/bracelets/:id/link  — Unlink bracelet
GET    /api/v1/bracelets/:id/owner — Resolve owner (internal)
```

### Connection Service
| Aspect | Detail |
|--------|--------|
| **Owns** | Connections, connection requests |
| **Publishes** | `ConnectionCreated`, `ConnectionRejected` |
| **Consumes** | `ConnectionAccepted` (creates connection with dedup) |
| **Database** | PostgreSQL (schema: `connections`) |

**Key endpoints:**
```
GET    /api/v1/connections              — List user connections
GET    /api/v1/connections/:id          — Connection detail
POST   /api/v1/connections/accept/:id   — Accept request
POST   /api/v1/connections/reject/:id   — Reject request
```

**Deduplication:**
```go
func UniqueHash(userA, userB, eventID uuid.UUID) string {
    a, b := userA.String(), userB.String()
    if a > b {
        a, b = b, a
    }
    raw := a + ":" + b + ":" + eventID.String()
    hash := sha256.Sum256([]byte(raw))
    return hex.EncodeToString(hash[:])
}
```

### Analytics Service
| Aspect | Detail |
|--------|--------|
| **Owns** | Aggregated metrics, projections, reports |
| **Publishes** | — |
| **Consumes** | ALL events (fan-out consumer) |
| **Database** | ClickHouse (analytics), Redis (real-time counters) |

**Computed projections:**
```
- connections_total(event_id)
- connections_per_user(event_id, user_id)
- connections_avg(event_id)
- connections_timeseries(event_id, interval)
- top_networkers(event_id, limit)
- graph_density(event_id)
```

### Notification Service
| Aspect | Detail |
|--------|--------|
| **Owns** | Push tokens, notification delivery |
| **Publishes** | — |
| **Consumes** | `ConnectionRequested`, `ConnectionCreated` |
| **Integrations** | Firebase Cloud Messaging (FCM), APNs |

---

## Data Model

```sql
-- USER SERVICE
CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(255) NOT NULL,
    email       VARCHAR(255) UNIQUE NOT NULL,
    company     VARCHAR(255),
    role        VARCHAR(255),
    avatar_url  TEXT,
    provider    VARCHAR(50) NOT NULL, -- 'google', 'apple', 'github'
    provider_id VARCHAR(255) NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now(),
    UNIQUE(provider, provider_id)
);

CREATE TABLE user_social_links (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id   UUID REFERENCES users(id) ON DELETE CASCADE,
    platform  VARCHAR(50) NOT NULL, -- 'github', 'linkedin', 'whatsapp', 'email', 'website'
    value     TEXT NOT NULL,
    visible   BOOLEAN DEFAULT true,
    UNIQUE(user_id, platform)
);

-- EVENT SERVICE
CREATE TABLE events (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         VARCHAR(255) NOT NULL,
    description  TEXT,
    location     VARCHAR(255) NOT NULL,
    city         VARCHAR(255),
    state        VARCHAR(50),
    starts_at    TIMESTAMPTZ NOT NULL,
    ends_at      TIMESTAMPTZ NOT NULL,
    organizer_id UUID NOT NULL,
    status       VARCHAR(20) DEFAULT 'upcoming', -- 'upcoming', 'active', 'ended'
    created_at   TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE event_participants (
    event_id   UUID REFERENCES events(id),
    user_id    UUID NOT NULL,
    joined_at  TIMESTAMPTZ DEFAULT now(),
    PRIMARY KEY (event_id, user_id)
);

-- BRACELET SERVICE
CREATE TABLE bracelets (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nfc_uid    VARCHAR(255) UNIQUE NOT NULL,
    otp_code   VARCHAR(10) NOT NULL,
    user_id    UUID,
    event_id   UUID,
    linked_at  TIMESTAMPTZ,
    status     VARCHAR(20) DEFAULT 'available', -- 'available', 'linked', 'deactivated'
    UNIQUE(nfc_uid, event_id)
);

-- CONNECTION SERVICE
CREATE TABLE connections (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_a      UUID NOT NULL,
    user_b      UUID NOT NULL,
    event_id    UUID NOT NULL,
    unique_hash VARCHAR(64) UNIQUE NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT now(),
    CHECK (user_a < user_b) -- canonical ordering
);

CREATE TABLE connection_requests (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_user_id  UUID NOT NULL,
    to_user_id    UUID NOT NULL,
    event_id      UUID NOT NULL,
    status        VARCHAR(20) DEFAULT 'pending', -- 'pending', 'accepted', 'rejected', 'expired'
    shared_links  JSONB DEFAULT '[]',
    created_at    TIMESTAMPTZ DEFAULT now(),
    responded_at  TIMESTAMPTZ
);

CREATE INDEX idx_connections_user_a ON connections(user_a);
CREATE INDEX idx_connections_user_b ON connections(user_b);
CREATE INDEX idx_connections_event  ON connections(event_id);
CREATE INDEX idx_conn_req_to_user   ON connection_requests(to_user_id, status);
```

---

## Kafka Topic Design

```
linker.user.registered        — partition by user_id
linker.user.updated           — partition by user_id
linker.bracelet.linked        — partition by bracelet_id
linker.bracelet.unlinked      — partition by bracelet_id
linker.nfc.scanned            — partition by scanner_user_id
linker.connection.requested   — partition by to_user_id
linker.connection.accepted    — partition by connection_request_id
linker.connection.rejected    — partition by connection_request_id
linker.connection.created     — partition by event_id
linker.event.created          — partition by event_id
linker.participant.joined     — partition by event_id
```

**Partition strategy:** Partition by the entity that owns the ordering guarantee. Connections partition by `event_id` so all connections for an event land on the same partition, enabling ordered analytics.

**Retention:** 7 days for operational topics, 90 days for analytics topics.

---

## Tech Stack

| Layer | Technology | Rationale |
|-------|-----------|-----------|
| **Mobile** | Flutter + Riverpod | Cross-platform, strong NFC support on Android, mature ecosystem |
| **Web Dashboard** | Next.js 15 + TailwindCSS | SSR for SEO, React ecosystem, real-time via WebSockets |
| **API Gateway** | Kong | Battle-tested, plugin ecosystem (JWT, rate-limit, CORS) |
| **Services** | Go 1.22 + Fiber | Low latency, small footprint, excellent concurrency |
| **Event Broker** | Apache Kafka (KRaft) | High throughput, durable, partition-based ordering |
| **Primary DB** | PostgreSQL 16 | ACID, JSON support, mature |
| **Cache** | Redis 7 (Cluster) | Sub-ms latency, pub/sub for real-time |
| **Analytics DB** | ClickHouse | Column-oriented, fast aggregations over billions of rows |
| **Object Storage** | S3 / MinIO | Report exports, avatar storage |
| **Auth** | OAuth 2.0 + JWT (short-lived access + refresh tokens) | Industry standard |
| **Push** | Firebase Cloud Messaging | Cross-platform push notifications |
| **Container** | Docker + Kubernetes (EKS) | Orchestration, auto-scaling |
| **CI/CD** | GitHub Actions | Integrated with repo, matrix builds |
| **Observability** | OpenTelemetry + Grafana + Loki + Prometheus | Full-stack observability |
| **IaC** | Terraform | Reproducible infrastructure |

---

## Scaling Strategy

### Horizontal Scaling

```
                    Load Balancer (ALB)
                          │
            ┌─────────────┼─────────────┐
            ▼             ▼             ▼
      ┌──────────┐  ┌──────────┐  ┌──────────┐
      │ API GW 1 │  │ API GW 2 │  │ API GW N │    ← Stateless, scale by CPU
      └────┬─────┘  └────┬─────┘  └────┬─────┘
           │              │              │
           ▼              ▼              ▼
      ┌──────────────────────────────────────┐
      │          Kafka Cluster (3 brokers)    │    ← Scale by adding partitions
      └──────────────────────────────────────┘
           │              │              │
           ▼              ▼              ▼
      ┌──────────┐  ┌──────────┐  ┌──────────┐
      │ Svc Pool │  │ Svc Pool │  │ Svc Pool │    ← Consumer groups, scale
      │ (Users)  │  │(Bracelet)│  │ (Conn)   │      by adding instances
      └──────────┘  └──────────┘  └──────────┘
```

### Scaling Dimensions

| Component | Scaling Trigger | Strategy |
|-----------|----------------|----------|
| API Gateway | CPU > 70% | HPA, add replicas |
| User Service | RPS > 5k | HPA, read replicas on DB |
| Bracelet Service | NFC scan throughput | HPA, Redis cache for hot lookups |
| Connection Service | Event size | HPA, partition by event_id |
| Analytics Service | Data volume | ClickHouse sharding, materialized views |
| Kafka | Partition lag | Add brokers, increase partitions |
| PostgreSQL | Read load | Read replicas, connection pooling (PgBouncer) |
| Redis | Memory > 80% | Cluster mode, add shards |

### Event-Day Burst Handling

For large events (10k+ participants):

1. **Pre-warm:** Scale services 30min before event start
2. **Bracelet cache:** Pre-load all bracelet→user mappings into Redis
3. **Connection batching:** Buffer ConnectionCreated events, flush every 100ms
4. **Dashboard throttling:** Dashboard polls at 5s intervals instead of real-time during peak

---

## Offline Handling (Mobile)

```
┌─────────────────────────────────────────────────┐
│                  Mobile App                      │
│                                                  │
│  ┌───────────┐    ┌──────────────┐              │
│  │  NFC Scan  │───►│ Local Queue   │              │
│  │  Handler   │    │ (SQLite)      │              │
│  └───────────┘    └──────┬───────┘              │
│                          │                       │
│                   ┌──────▼───────┐              │
│                   │ Sync Manager  │              │
│                   │              │              │
│                   │ • Connectivity│              │
│                   │   listener   │              │
│                   │ • Retry with │              │
│                   │   exp backoff│              │
│                   │ • Conflict   │              │
│                   │   resolution │              │
│                   └──────┬───────┘              │
│                          │                       │
│                   Online │                       │
│                          ▼                       │
│                   ┌──────────────┐              │
│                   │  API Client   │──────────►  │
│                   └──────────────┘    Server    │
│                                                  │
└─────────────────────────────────────────────────┘
```

**Queue strategy:**
- Scans are stored in local SQLite with `status: pending|synced|failed`
- On connectivity restore, sync in FIFO order
- Exponential backoff on failure (1s, 2s, 4s, 8s, max 30s)
- Events older than 1 hour are discarded (stale scan)

---

## Security Architecture

```
┌─────────────┐     ┌──────────────┐     ┌──────────────┐
│  OAuth 2.0   │────►│  Auth Service │────►│  JWT Issuer   │
│  Provider    │     │  (validate)  │     │              │
│  Google/Apple│     └──────────────┘     │  Access: 15m │
│  GitHub      │                          │  Refresh: 7d │
└─────────────┘                          └──────┬───────┘
                                                │
                                                ▼
                                         ┌──────────────┐
                                         │  API Gateway  │
                                         │  JWT Verify   │
                                         │  on every req │
                                         └──────────────┘
```

**Key policies:**
- All traffic over TLS 1.3
- JWT access tokens: 15-minute expiry, RS256 signed
- Refresh tokens: 7-day expiry, stored in HttpOnly cookies (web) or secure storage (mobile)
- Rate limiting: 100 req/min per user, 10 req/sec for NFC scans
- Bracelet OTP: 6-digit, expires in 10 minutes, single-use
- Event validation: Gateway validates event payload schemas before publishing to Kafka

---

## Observability

### Distributed Tracing

Every request gets a `trace_id` at the API Gateway. It propagates through Kafka message headers and service-to-service calls via OpenTelemetry.

```
trace_id: abc-123
├── API Gateway (2ms)
│   └── Kafka Produce: nfc.scanned (1ms)
├── Bracelet Service (5ms)
│   ├── Redis GET bracelet:xyz (0.3ms)
│   └── Kafka Produce: connection.requested (1ms)
├── Notification Service (12ms)
│   └── FCM Push (10ms)
└── Connection Service (8ms)
    ├── PostgreSQL INSERT (3ms)
    └── Kafka Produce: connection.created (1ms)
```

### Key Metrics (Prometheus)

```
linker_nfc_scans_total{event_id}
linker_connections_created_total{event_id}
linker_connection_latency_seconds{quantile="0.99"}
linker_kafka_consumer_lag{topic, group}
linker_api_request_duration_seconds{method, path, status}
linker_active_websocket_connections{service}
```

### Alerts

| Alert | Condition | Severity |
|-------|-----------|----------|
| High scan latency | p99 > 300ms for 5min | Critical |
| Consumer lag | Lag > 1000 for 2min | Warning |
| Connection failures | Error rate > 5% for 1min | Critical |
| DB connection pool | Available < 10% for 1min | Warning |

---

## Directory Structure (Monorepo)

```
linker/
├── apps/
│   ├── mobile/                  # Flutter app
│   │   ├── lib/
│   │   │   ├── features/
│   │   │   │   ├── auth/
│   │   │   │   ├── profile/
│   │   │   │   ├── scan/
│   │   │   │   ├── connections/
│   │   │   │   └── events/
│   │   │   ├── core/
│   │   │   │   ├── nfc/
│   │   │   │   ├── sync/
│   │   │   │   └── storage/
│   │   │   └── shared/
│   │   └── pubspec.yaml
│   │
│   └── dashboard/               # Next.js organizer dashboard
│       ├── src/
│       │   ├── app/
│       │   ├── components/
│       │   └── lib/
│       └── package.json
│
├── services/
│   ├── gateway/                 # Kong config
│   ├── user-service/
│   │   ├── cmd/
│   │   ├── internal/
│   │   │   ├── domain/
│   │   │   ├── handler/
│   │   │   ├── repository/
│   │   │   └── event/
│   │   ├── Dockerfile
│   │   └── go.mod
│   ├── event-service/
│   ├── bracelet-service/
│   ├── connection-service/
│   ├── analytics-service/
│   └── notification-service/
│
├── shared/
│   ├── proto/                   # Event schemas (protobuf)
│   └── contracts/               # API contracts (OpenAPI)
│
├── infra/
│   ├── terraform/
│   ├── k8s/
│   └── docker-compose.yml       # Local dev
│
├── docs/
│   └── architecture/
│
└── .github/
    └── workflows/
```

---

## Local Development

```yaml
# docker-compose.yml (simplified)
services:
  postgres:
    image: postgres:16
    ports: ["5432:5432"]

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]

  kafka:
    image: confluentinc/cp-kafka:7.6.0
    ports: ["9092:9092"]

  clickhouse:
    image: clickhouse/clickhouse-server:24
    ports: ["8123:8123"]

  user-service:
    build: ./services/user-service
    depends_on: [postgres, kafka]

  bracelet-service:
    build: ./services/bracelet-service
    depends_on: [postgres, kafka, redis]

  connection-service:
    build: ./services/connection-service
    depends_on: [postgres, kafka]

  analytics-service:
    build: ./services/analytics-service
    depends_on: [kafka, clickhouse]
```

---

## Summary

| Decision | Choice | Why |
|----------|--------|-----|
| Architecture | Event-Driven Microservices | Decoupled, scalable, real-time |
| Broker | Kafka (KRaft) | Throughput, durability, ordering |
| Services language | Go | Performance, concurrency, small containers |
| Mobile | Flutter | Single codebase, NFC support |
| Dashboard | Next.js | SSR, React ecosystem |
| Primary DB | PostgreSQL | Reliability, JSON, ecosystem |
| Analytics | ClickHouse | Fast aggregations at scale |
| Cache | Redis | Sub-ms reads, pub/sub |
| Auth | OAuth 2.0 + JWT | Industry standard, stateless |
| Consistency | Eventual | Acceptable for networking use case |
| Dedup | Canonical hash | Prevents duplicate connections |
| Offline | Local queue + sync | Handles intermittent connectivity |

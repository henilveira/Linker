# Linker — Event Catalog

All domain events in the system. Every event follows a standard envelope:

```json
{
  "id": "uuid",
  "type": "EventName",
  "source": "service-name",
  "timestamp": "2026-03-22T14:00:00Z",
  "correlation_id": "uuid",
  "data": { }
}
```

---

## User Domain

### UserRegistered

Published when a user completes OAuth registration.

```json
{
  "type": "UserRegistered",
  "source": "user-service",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Henrique Ataide",
    "email": "henriqueataide.dev@gmail.com",
    "provider": "github"
  }
}
```

| Consumer | Action |
|----------|--------|
| Event Service | Allows user to join events |
| Analytics Service | Increments registered users counter |

### UserUpdated

Published when profile fields change.

```json
{
  "type": "UserUpdated",
  "source": "user-service",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "changed_fields": ["company", "role"]
  }
}
```

| Consumer | Action |
|----------|--------|
| Analytics Service | Updates user metadata in projections |

---

## Bracelet Domain

### BraceletLinked

Published when a user enters the correct OTP and links a wristband.

```json
{
  "type": "BraceletLinked",
  "source": "bracelet-service",
  "data": {
    "bracelet_id": "NFC-A7B3C9D1",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "event_id": "660e8400-e29b-41d4-a716-446655440001",
    "otp_code": "739241"
  }
}
```

| Consumer | Action |
|----------|--------|
| Event Service | Marks user as checked-in |
| Analytics Service | Increments active participants |

### BraceletUnlinked

Published when a bracelet is deactivated or reassigned.

```json
{
  "type": "BraceletUnlinked",
  "source": "bracelet-service",
  "data": {
    "bracelet_id": "NFC-A7B3C9D1",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "reason": "event_ended"
  }
}
```

---

## NFC Domain

### NFCScanned

Published by the API Gateway when a user scans another user's wristband.

```json
{
  "type": "NFCScanned",
  "source": "api-gateway",
  "data": {
    "scanner_user_id": "550e8400-e29b-41d4-a716-446655440000",
    "scanned_bracelet_id": "NFC-B2D4E6F8",
    "scan_timestamp": "2026-03-22T15:30:00Z",
    "selected_links": ["github", "linkedin"]
  }
}
```

| Consumer | Action |
|----------|--------|
| Bracelet Service | Resolves bracelet → user, publishes `ConnectionRequested` |
| Analytics Service | Increments scan counter |

**Note:** `selected_links` contains which social networks the scanner chose to share in this connection.

---

## Connection Domain

### ConnectionRequested

Published by Bracelet Service after resolving the scanned bracelet to a user.

```json
{
  "type": "ConnectionRequested",
  "source": "bracelet-service",
  "data": {
    "request_id": "770e8400-e29b-41d4-a716-446655440002",
    "from_user_id": "550e8400-e29b-41d4-a716-446655440000",
    "from_user_name": "Henrique Ataide",
    "from_user_role": "Product Manager",
    "from_user_company": "Ágora Tech",
    "to_user_id": "880e8400-e29b-41d4-a716-446655440003",
    "event_id": "660e8400-e29b-41d4-a716-446655440001",
    "shared_links": ["github", "linkedin"]
  }
}
```

| Consumer | Action |
|----------|--------|
| Notification Service | Sends push to `to_user_id` with drawer prompt |
| Connection Service | Creates pending request |
| Analytics Service | Increments pending connections |

### ConnectionAccepted

Published when the receiving user taps "Sim, conectar" in the drawer.

```json
{
  "type": "ConnectionAccepted",
  "source": "connection-service",
  "data": {
    "request_id": "770e8400-e29b-41d4-a716-446655440002",
    "from_user_id": "550e8400-e29b-41d4-a716-446655440000",
    "to_user_id": "880e8400-e29b-41d4-a716-446655440003",
    "event_id": "660e8400-e29b-41d4-a716-446655440001"
  }
}
```

| Consumer | Action |
|----------|--------|
| Connection Service | Creates connection (with dedup hash), publishes `ConnectionCreated` |

### ConnectionRejected

Published when the receiving user taps "Não".

```json
{
  "type": "ConnectionRejected",
  "source": "connection-service",
  "data": {
    "request_id": "770e8400-e29b-41d4-a716-446655440002",
    "from_user_id": "550e8400-e29b-41d4-a716-446655440000",
    "to_user_id": "880e8400-e29b-41d4-a716-446655440003",
    "reason": "user_declined"
  }
}
```

### ConnectionCreated

Published after a connection is persisted and deduplicated.

```json
{
  "type": "ConnectionCreated",
  "source": "connection-service",
  "data": {
    "connection_id": "990e8400-e29b-41d4-a716-446655440004",
    "user_a": "550e8400-e29b-41d4-a716-446655440000",
    "user_b": "880e8400-e29b-41d4-a716-446655440003",
    "event_id": "660e8400-e29b-41d4-a716-446655440001",
    "unique_hash": "a1b2c3d4e5f6..."
  }
}
```

| Consumer | Action |
|----------|--------|
| Notification Service | Sends confirmation push to both users |
| Analytics Service | Updates all connection projections |
| Projection Builder | Updates read models for dashboard |

---

## Event Domain

### EventCreated

```json
{
  "type": "EventCreated",
  "source": "event-service",
  "data": {
    "event_id": "660e8400-e29b-41d4-a716-446655440001",
    "name": "Liga Day",
    "location": "Ágora Tech Park",
    "city": "Joinville",
    "state": "SC",
    "starts_at": "2026-03-22T14:00:00Z",
    "ends_at": "2026-03-22T20:00:00Z",
    "organizer_id": "aaa..."
  }
}
```

### ParticipantJoined

```json
{
  "type": "ParticipantJoined",
  "source": "event-service",
  "data": {
    "event_id": "660e8400-e29b-41d4-a716-446655440001",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "joined_at": "2026-03-22T14:05:00Z"
  }
}
```

---

## Idempotency Contract

Every consumer **must** be idempotent. Implementation strategy:

```go
// Before processing any event:
processed, err := repo.IsEventProcessed(ctx, event.ID)
if err != nil {
    return err
}
if processed {
    log.Info("event already processed, skipping", "event_id", event.ID)
    return nil
}

// Process event...

// After successful processing:
err = repo.MarkEventProcessed(ctx, event.ID)
```

Processed events are tracked in a `processed_events` table per service:

```sql
CREATE TABLE processed_events (
    event_id    UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ DEFAULT now()
);

-- Cleanup: DELETE WHERE processed_at < now() - interval '7 days'
```

---

## Dead Letter Queue

Failed events after 3 retries are routed to DLQ topics:

```
linker.dlq.connection.requested
linker.dlq.nfc.scanned
linker.dlq.connection.accepted
```

DLQ events are monitored and can be manually replayed via an admin endpoint:

```
POST /admin/dlq/replay
{
  "topic": "linker.dlq.connection.requested",
  "event_ids": ["uuid1", "uuid2"]
}
```

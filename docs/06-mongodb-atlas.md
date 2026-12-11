# 06 · MongoDB Atlas

## Create a free cluster
1. https://cloud.mongodb.com → create project → **Create cluster** → M0 (free).
2. **Database Access** → add a database user (username and password).
3. **Network Access** → add IP address. Use your current IP, or `0.0.0.0/0` for dev only.
4. **Connect → Drivers → Go**: copy the `mongodb+srv://...` string.
5. Put it in the root `.env`:
   ```
   MONGODB_URI=mongodb+srv://user:pass@cluster0.xxxxx.mongodb.net/?retryWrites=true&w=majority&appName=LocationTelemetry
   MONGODB_DATABASE=location_telemetry
   ```
6. `docker compose up -d --force-recreate backend`. The dashboard should show **Connected** with latency.

## How the connection string works
- `mongodb+srv://` → the driver does a DNS **SRV** lookup to discover all replica-set members, so you don't list hosts.
- TLS is on by default for SRV URIs.
- `retryWrites=true` retries a write once on transient network or primary-election errors.
- `w=majority` acknowledges a write only after a majority of replicas have it (durability).
- The database is **not** taken from the URI path; we choose it with `MONGODB_DATABASE`.

## Driver usage in this project
```go
client, _ := mongo.Connect(ctx, options.Client().ApplyURI(uri).
    SetServerAPIOptions(options.ServerAPI(options.ServerAPIVersion1)).
    SetMaxPoolSize(50))
client.Ping(ctx, readpref.Primary())
db := client.Database("location_telemetry")
```
- One client for the whole app (pooled, goroutine-safe).
- MongoDB creates databases and collections lazily, on first insert.

## Collections and indexes (created on startup by `database.EnsureIndexes`)
| Collection | Document | Indexes |
|---|---|---|
| `users` | `{_id, username, email, passwordHash, createdAt}` | unique `email`, unique `username` |
| `messages` | `{_id, roomId, senderId, senderName, content, timestamp}` | `{roomId:1, timestamp:-1}` |
| `locations` | every GPS fix: `{deviceId, userId, username, latitude, longitude, accuracy, speed?, heading?, location: GeoJSON, source, timestamp}` | `2dsphere(location)`, `{deviceId:1, timestamp:-1}`, **TTL** on `timestamp` |
| `device_status` | latest fix per device (same shape) | unique `deviceId`, `2dsphere(location)`, `{timestamp:-1}` |

```json
// locations / device_status
{
  "deviceId": "android-1a2b3c4d", "userId": "6b1b...", "username": "alice",
  "latitude": 12.9716, "longitude": 77.5946, "accuracy": 8,
  "location": { "type": "Point", "coordinates": [77.5946, 12.9716] },   // [lng, lat]!
  "source": "ws", "timestamp": ISODate("2026-12-11T10:00:00Z")
}
```
### Why each index
- **2dsphere** makes `$nearSphere` / `$geoWithin` possible (`GET /api/locations/nearby`). It requires
  GeoJSON, so we store `location` alongside the human-friendly `latitude/longitude`.
- **TTL** (`expireAfterSeconds = LOCATION_TTL_DAYS*86400`): a background task deletes history older than N days.
  Storage stays bounded without cron jobs. Changing the TTL later requires dropping the index
  (or `collMod`); the app logs a warning on conflict.
- **device_status** pattern: "latest position of every device" over raw history would need a
  `$sort + $group` aggregation over a large collection. An **upsert per fix** turns it into an indexed read.
  The upsert filter `timestamp < new` ensures late background pings never overwrite a newer fix.
- `{roomId:1, timestamp:-1}` supports chat history with **cursor paging** (`before=<timestamp>`), which stays
  fast on deep pages unlike `skip`.
- Unique email/username: the DB enforces uniqueness even under concurrent registrations.

### Alternative: time-series collection
For very high write volume, a time-series collection (`timeField: timestamp, metaField: deviceId`)
compresses better. We used a regular collection because it supports 2dsphere + TTL simply.

## Common errors
| Error | Cause |
|---|---|
| `server selection error: context deadline exceeded` | IP not in Network Access list, or a firewall/VPN is blocking port 27017 |
| `authentication failed` | Wrong user/password, or the password has unencoded `@ : / ?` |
| `no such host` / SRV lookup failed | Typo in cluster host, or DNS issues in the network |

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

## Planned data model (telemetry)
```json
// collection: locations
{
  "_id": ObjectId,
  "deviceId": "truck-17",
  "location": { "type": "Point", "coordinates": [77.5946, 12.9716] },  // [lng, lat]!
  "speed": 42.5, "heading": 180,
  "recordedAt": ISODate("2026-12-11T10:00:00Z")
}
```
Indexes to add:
- `{ deviceId: 1, recordedAt: -1 }` for "latest positions of a device"
- `{ location: "2dsphere" }` for geo queries (`$near`, `$geoWithin`)
- Consider a **time-series collection** (`timeseries: {timeField: "recordedAt", metaField: "deviceId"}`) for high-volume telemetry.

## Common errors
| Error | Cause |
|---|---|
| `server selection error: context deadline exceeded` | IP not in Network Access list, or a firewall/VPN is blocking port 27017 |
| `authentication failed` | Wrong user/password, or the password has unencoded `@ : / ?` |
| `no such host` / SRV lookup failed | Typo in cluster host, or DNS issues in the network |

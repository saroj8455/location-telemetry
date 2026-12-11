# Documentation index

This folder is both the **project manual** and **learning / interview material**.
Each document explains *what* we built and *why*, so you can defend every decision in an interview.

| # | Doc | You will learn |
|---|---|---|
| 01 | [Architecture](01-architecture.md) | The big picture, REST + WebSocket request flows |
| 02 | [Getting started](02-getting-started.md) | Run with Docker in one command; local dev without Docker |
| 03 | [Backend (Go)](03-backend.md) | Layout, net/http routing, middleware, repositories, graceful shutdown, testing |
| 04 | [Frontend (Angular 17)](04-frontend.md) | Standalone components, signals, services, guards, Material + Bootstrap |
| 05 | [Docker](05-docker.md) | Multi-stage builds, distroless, compose, healthchecks, nginx (incl. WebSocket proxy) |
| 06 | [MongoDB Atlas](06-mongodb-atlas.md) | Cluster setup, collections, 2dsphere + TTL indexes, driver pooling |
| 07 | [API reference](07-api-reference.md) | Every REST endpoint and WebSocket event |
| 08 | [Decisions (ADR)](08-decisions.md) | Architecture Decision Records: choices and trade-offs |
| 09 | [Interview Q&A](09-interview-qa.md) | Likely questions about this stack, with answers |
| 10 | [Real-time feature plan](10-realtime-feature-plan.md) | Feasibility, phases, status, backlog |
| 11 | [WebSockets and the hub](11-websocket-hub.md) | Handshake, protocol, channel-based hub, reconnect, scaling |
| 12 | [Auth: JWT + bcrypt](12-auth-jwt.md) | Token flow, verification pitfalls, security decisions |
| 13 | [Capacitor and Android](13-capacitor-android.md) | Background GPS, plugins, **testing on a real phone over USB** |
| 14 | [Deploy to Ubuntu](14-deployment-ubuntu.md) | Static binary, systemd, nginx + TLS + WebSocket |

Suggested reading order for a newcomer: 01 → 02 → 10 → 07 → 03 → 11 → 12 → 04 → 13 → 05 → 06 → 14 → 08 → 09.

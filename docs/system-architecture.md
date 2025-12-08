# System Architecture

## High-level Architecture

```
School LAN (Local Sync Server) <---> Cloud Sync Service (Golang) <---> Cloud DB
(Postgres) + Object Storage (S3/Spaces) + Redis
^
|
Teacher / Admin PCs (Browser)
v
Admin Web UI / Parent Portal
```

## Components

### Local Sync Server (Edge node)
- Lightweight server installed on school-hosted machine
- Local PostgreSQL instance
- Application service with identical backend logic
- Teachers connect via browser (LAN)
- Syncs with Cloud Sync Service when internet is available

### Cloud Sync Service
- Central authoritative service hosted in the cloud
- Accepts synchronization pushes from Local Sync Servers
- Provides API endpoints for parents and remote admins

### Clients
- Modern browser clients (React)
- Works with Local Sync Server by default
- Fallback to Cloud Sync Service when outside LAN

## Tech Stack

### Backend
- **Golang** (>=1.20) - Fast, concurrency primitives
- **Gin** - Lightweight HTTP router
- **GORM** - ORM with Postgres support
- **pgx** - Postgres driver

### Database
- **PostgreSQL** - ACID compliance, JSONB support

### Cache & Queue
- **Redis** - Caching, session store, job queue

### Storage
- **DigitalOcean Spaces** (S3-compatible) or **AWS S3**

### Payments
- **Chapa** & **Telebirr** SDKs/APIs

### Frontend
- **React** (TypeScript) + Vite / Next.js

### Deployment
- **Docker** + docker-compose for Local Sync Server
- **Kubernetes** (optional) for Cloud Sync Service
- **CI/CD**: GitHub Actions

## Offline-First / Synchronization Design

### Goals
- Teachers can mark attendance and enter grades while offline
- No data loss and deterministic conflict resolution

### Approach: Local-first with Operational Logs
- Every write action stored as immutable operation (oplog)
- Local writes update Local DB immediately and append to oplog
- Sync scheduler pushes oplog batches to Cloud Sync Service
- Cloud applies oplog entries in received order

### Conflict Resolution
- Attendance & Marks: Last-writer-wins by timestamp
- User Profile Changes: Cloud's most recent update wins

## Security Architecture

- Authentication: JWT (short-lived) + refresh tokens (server-side)
- Passwords: bcrypt hashed (cost >=12)
- 2FA: TOTP (Google Authenticator) or SMS
- Transport: TLS everywhere
- Data encryption: Sensitive fields encrypted at rest
- RBAC: Centralized permission checks
- Audit logs: All changes to financial and critical data recorded




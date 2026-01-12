# FORUM

A powerful, **Hacker News inspired** web forum built with Go. This platform facilitates deep user engagement through tiered content moderation, nested discussions, and a robust role-based access control system, all wrapped in a sleek, vintage-modern aesthetic.

---

## Core Features

*   **Tiered RBAC (Role-Based Access Control):** Granular permissions for Admins, Moderators, and Users.
*   **Sophisticated Content Lifecycle:** Approval workflows for posts and comments with community reporting.
*   **Real-time Interactions:** WebSocket-powered private messaging with **image support**, notifications, and typing indicators.
*   **Nested Discussions:** Recursive comment engine with visual threading and depth limitations.
*   **Identity Injection:** Standardized architecture for secure user identity management across all handlers.
*   **Staff Dashboard:** Centralized tools for content moderation, user management, and report resolution.

---

## Tech Stack

*   **Core Engine:** Go (Golang) 1.24+ (Standard library focused)
*   **Real-time:** WebSocket Hub for instant synchronization.
*   **Storage:** SQLite3 with sophisticated schema constraints.
*   **Caching:** In-memory TTL-based cache for frequently accessed data.
*   **Architecture:** **Modern Single Page Application (SPA)** with a Clean Architecture backend.
*   **Security:** 
    *   `bcrypt` password hashing.
    *   Hardened HTTPS with HSTS & Secure Headers (CSP, XSS-Protection).
    *   OAuth2 (Google & GitHub) integration.
    *   Enhanced Rate Limiting: Per-user & IP-based with standard headers.

---

## Project Architecture

### Directory Structure

```text
real-time-forum/
├── assets/             # Static assets, database files, and schema
│   ├── database/       # SQLite database and SQL migrations/schema
│   └── static/         # Frontend SPA (HTML, CSS, JavaScript)
├── bin/                # Compiled binaries (git-ignored)
├── certs/              # SSL certificates for HTTPS (git-ignored)
├── cmd/                # Entry points for the application
│   └── server/         # Main server application
├── internal/           # Private Go code (handlers, usecases, repositories)
├── scripts/            # Shell scripts for automation and Docker
├── .env                # Environment variables (git-ignored)
├── go.mod              # Go module definition
├── package.json        # Node.js dependencies for frontend testing
├── Dockerfile          # Containerization setup
└── vitest.config.js    # Vitest configuration for SPA tests
```

### 3-Tier Layered Architecture

The codebase follows **Clean Architecture** principles to ensure high maintainability and testability.

```text
┌─────────────────────────────────────────┐
│         Presentation Layer              │
│  (Handlers - HTTP/WebSocket)            │
│  • Parse requests & Validate input      │
│  • Return consistent JSON/HTML          │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│         Business Logic Layer            │
│  (UseCases - Domain Logic)              │
│  • Orchestrate business rules           │
│  • Trigger notifications & audit logs   │
└──────────────┬──────────────────────────┘
               │
┌──────────────▼──────────────────────────┐
│         Data Access Layer               │
│  (Repositories - Database)              │
│  • Execute optimized SQL queries        │
│  • Handle persistence & transactions    │
└─────────────────────────────────────────┘
```

---

## Installation & Setup

### 1. Environment Configuration
Create a `.env` file in the project root:

```env
PORT=8443
DB_PATH=./assets/database/forum.db
SCHEMA_PATH=./assets/database/schema.sql
STATIC_DIR=./assets/static/
FORCE_HTTPS=true

# TLS/SSL Certificates
CERT_FILE=./certs/cert.pem
KEY_FILE=./certs/key.pem

# OAuth Credentials
GOOGLE_CLIENT_ID=your_google_id
GOOGLE_CLIENT_SECRET=your_google_secret
GOOGLE_REDIRECT_URI=https://localhost:8443/auth/google/callback

GITHUB_CLIENT_ID=your_github_id
GITHUB_CLIENT_SECRET=your_github_secret
GITHUB_REDIRECT_URI=https://localhost:8443/auth/github/callback
```

### 2. SSL Certificate Generation (Local)
Self-signed certificates are required for local HTTPS:
```bash
mkdir -p certs
openssl req -x509 -newkey rsa:4096 -keyout certs/key.pem -out certs/cert.pem -sha256 -days 365 -nodes
```

### 3. Execution

#### Local Development
```bash
go build -o bin/real-time-forum ./cmd/server/main.go && ./bin/real-time-forum
```

#### Using Docker
```bash
chmod +x scripts/runserver.sh
./scripts/runserver.sh 8443
```

> **Note:** Access the site via **`https://localhost:8443`**. Your browser will show a security warning due to the self-signed certificate.

---

## Code Quality & Standards

This project has undergone extensive refactoring to meet production-level standards.

### Standards & Guidelines
- **Function length**: Max 40-50 lines to ensure a single responsibility.
- **Cyclomatic complexity**: Target below 10 per function.
- **Documentation**: 90%+ coverage for all public APIs and complex logic.
- **Error Handling**: Use of structured error types (`ValidationError`, `NotFoundError`).
- **Constants**: All non-trivial literals extracted to documented constants.

### Performance & Security Decisions
- **SQLite Advantage**: Zero configuration, ACID compliance, and excellent read performance.
- **WebSocket Efficiency**: Persistent connections eliminate polling overhead for chat and alerts.
- **Smart Caching**: In-memory TTL cache reduces redundant database hits for static data like categories.
- **Rate Limit Headers**: Transparently communicates limits via `X-RateLimit` headers.

---

## Testing

We maintain **exceptional coverage** and professional-grade verification infrastructure.

### Backend (Go)
Comprehensive unit and integration tests using domain-specific mocks.
```bash
go test ./...         # Run all tests
go test -cover ./...  # Check coverage
```
- **Coverage Highlights:** Web (96%), Models (96%), Audit (91%), Auth (86%).
- **Mocking**: Follows a flexible **function pointer pattern** in `internal/testutil/`.

### Frontend (JavaScript/SPA)
**130 tests** using **Vitest** and **JSDOM**.
```bash
npm install           # First time setup
npm test              # Run Vitest
npm run coverage      # Generate HTML report
```
- **Coverage Highlights:** API (100%), State (100%), Components (90-100%).
- **Utilities**: `TestUtils.js` provides centralized helpers for form submission and API mocking.

---

## Database Topology

Engineered for integrity with cascading deletes and relationship constraints.

```mermaid
erDiagram
    USERS ||--o{ SESSIONS : "manages"
    USERS ||--o{ POSTS : "authors"
    USERS ||--o{ COMMENTS : "participates"
    USERS ||--o{ LIKES : "votes"
    USERS ||--o{ REPORTS : "files"
    USERS ||--o{ NOTIFICATIONS : "receives"
    USERS ||--o{ MESSAGES : "exchanges"
    USERS ||--o{ AUDIT_LOGS : "triggers"
    POSTS ||--o{ COMMENTS : "contains"
    POSTS ||--o{ POST_CATEGORIES : "tagged"
    CATEGORIES ||--o{ POST_CATEGORIES : "defines"
    COMMENTS ||--o{ COMMENTS : "replies"
    MODERATOR_REQUESTS ||--|| USERS : "requested_by"

    USERS {
        int id PK
        string username "UNIQUE"
        string email "UNIQUE"
        string role
        string password_hash
        datetime created_at
    }
    POSTS {
        int id PK
        int user_id FK
        string title
        string body
        string approval_status
        boolean approved
        datetime created_at
    }
    COMMENTS {
        int id PK
        int post_id FK
        int user_id FK
        int parent_id FK
        int depth
        string body
        string approval_status
        datetime created_at
    }
    CATEGORIES {
        int id PK
        string name "UNIQUE"
    }
    POST_CATEGORIES {
        int post_id FK
        int category_id FK
    }
    REPORTS {
        int id PK
        int reporter_id FK
        string target_type
        int target_id
        string reason
        string status
        datetime created_at
    }
    LIKES {
        int id PK
        int user_id FK
        int target_id
        string target_type
        int value
    }
    NOTIFICATIONS {
        int id PK
        int user_id FK
        int actor_id FK
        string notification_type
        string target_type
        int target_id
        boolean is_read
        datetime created_at
    }
    MESSAGES {
        int id PK
        int sender_id FK
        int receiver_id FK
        string body
        string image_url
        datetime created_at
    }
    AUDIT_LOGS {
        int id PK
        int user_id FK
        string action
        string details
        datetime created_at
    }
    SESSIONS {
        string id PK
        int user_id FK
        datetime expires_at
    }
    MODERATOR_REQUESTS {
        int id PK
        int user_id FK
        string status
        datetime requested_at
    }
```

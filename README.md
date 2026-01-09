# FORUM

A powerful, **Hacker News inspired** web forum built with Go. This platform facilitates deep user engagement through tiered content moderation, nested discussions, and a robust role-based access control system, all wrapped in a sleek, vintage-modern aesthetic.

---

## Technologies Used

*   **Core Engine:** Go (Golang) 1.24+
*   **Framework:** Standard Library (`net/http`) — zero external web frameworks for maximum performance.
*   **Real-time:** WebSocket Hub for instant private messaging and notifications.
*   **Storage:** SQLite3 with sophisticated schema constraints and CGO-enabled drivers.
*   **Architecture:** **Modern Single Page Application (SPA)** with a Go backend.
*   **UI/UX:** Component-based view system with centralized state synchronization via `UIController`.
*   **Security:** 
    *   Industry-standard `bcrypt` for cryptographic password hashing.
    *   Database-backed session management with UTC-accurate expiration.
    *   **Tiered RBAC (Role-Based Access Control):** Granular permissions for Admins, Moderators, and Users.
    *   **OAuth2 Integration:** Seamless login via Google and GitHub.
    *   **Hardened HTTPS:** Mandatory TLS/SSL with HSTS (Strict-Transport-Security).
    *   **Rate Limiting:** Fixed-window rate limiter to prevent brute-force and DoS attacks.
    *   **Secure Headers:** CSP, XSS-Protection, and X-Frame-Options enforced.

---

## Project Architecture

The codebase follows a modular, package-based architecture designed for high maintainability and definitive separation of concerns.

```text
real-time-forum/
├── assets/          # Templates, Static files (SPA logic), Database & Schema
│   ├── static/      # JavaScript components, views, and styles
│   └── templates/   # Go HTML templates (Server-side & SPA layout)
├── bin/             # Compiled Go binaries
├── certs/           # SSL Certificates
├── cmd/             # Application entrypoints (main.go)
├── internal/        # Private Go application code (business logic)
├── scripts/         # Development and maintenance scripts (runserver.sh)
├── .env             # Environment configuration
├── package.json     # Node.js dependencies and scripts
├── vitest.config.js # Frontend testing configuration
├── go.mod           # Go module definition
├── Dockerfile       # Containerization setup
└── README.md        # Documentation
```

---

## Database Topology

Our database schema is engineered for integrity, featuring cascading deletes, complex unique constraints, and status-driven content visibility.

```mermaid
erDiagram
    USERS {
        int id PK
        string username "UNIQUE"
        string email "UNIQUE"
        string password_hash
        string role
        string google_id
        string github_id
        int age
        string gender
        string first_name
        string last_name
        datetime created_at
    }
    SESSIONS {
        string id PK
        int user_id FK
        datetime created_at
        datetime expires_at
    }
    POSTS {
        int id PK
        int user_id FK
        string title
        string body
        string image_url
        string approval_status
        boolean approved
        datetime created_at
    }
    COMMENTS {
        int id PK
        int user_id FK
        int post_id FK
        int parent_id FK
        string body
        int depth
        string approval_status
        boolean approved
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
    LIKES {
        int id PK
        int user_id FK
        int target_id
        string target_type
        int value
    }
    MODERATOR_REQUESTS {
        int id PK
        int user_id FK
        datetime requested_at
    }
    REPORTS {
        int id PK
        int reporter_id FK
        string target_type
        int target_id
        string reason
        string description
        string status
        datetime created_at
    }
    NOTIFICATIONS {
        int id PK
        int user_id FK
        int actor_id FK
        string target_type
        int target_id
        string notification_type
        boolean is_read
        datetime created_at
    }

    USERS ||--o{ SESSIONS : "manages"
    USERS ||--o{ POSTS : "authors"
    USERS ||--o{ COMMENTS : "participates"
    USERS ||--o{ LIKES : "votes"
    USERS ||--o{ REPORTS : "files"
    POSTS ||--o{ COMMENTS : "contains"
    POSTS ||--o{ POST_CATEGORIES : "tagged"
    CATEGORIES ||--o{ POST_CATEGORIES : "defines"
    COMMENTS ||--o{ COMMENTS : "replies"
    NOTIFICATIONS ||--|| USERS : "received_by"
    MODERATOR_REQUESTS ||--|| USERS : "requested_by"
    POSTS ||--o{ REPORTS : "has"
    COMMENTS ||--o{ REPORTS : "has"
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

### 2. SSL Certificate Generation
For local development, you need self-signed certificates in the `certs/` folder:
```bash
mkdir -p certs
openssl req -x509 -newkey rsa:4096 -keyout certs/key.pem -out certs/cert.pem -sha256 -days 365 -nodes
```

### 3. Execution

#### Local Development
```bash
# Start the engine from root
go build -o bin/real-time-forum ./cmd/server/main.go && ./bin/real-time-forum
```

#### Using Docker
```bash
# Make the script executable
chmod +x scripts/runserver.sh

# Run with desired mapping (e.g., localhost:8443)
./scripts/runserver.sh 8443
```

> **Note:** Since the application enforces HSTS and uses self-signed certificates, your browser will show a security warning. Click **"Advanced"** -> **"Proceed to localhost"**. Always access the site via **`https://localhost:8443`**.

---

## Testing

The project maintains **exceptional test coverage** with professional-grade test infrastructure:
- **Frontend**: 87% coverage with 130 tests
- **Backend**: 85%+ coverage across all modules
- **Total**: Zero flaky tests, comprehensive edge case coverage

### Backend (Go)

Comprehensive unit and integration tests for all layers using domain-specific mock repositories.

```bash
# Run all backend tests
go test ./...

# Run with coverage report
go test -cover ./...

# Run with verbose output
go test -v ./...

# Run specific package tests
go test ./internal/auth
```

#### Test Coverage by Module
- **web**: 96.6% - HTTP utilities and decorators
- **models**: 96.2% - Domain models and validation
- **audit**: 91.9% - Audit logging
- **comments**: 88.1% - Comment management
- **sessions**: 88.0% - Session handling
- **auth**: 86.2% - Authentication
- **admin**: 85.5% - Admin operations
- **categories**: 85.3% - Category management

#### Test Organization
Backend mocks are organized by domain in `internal/testutil/`:
- **`mocks_auth.go`** - Authentication & user mocks
- **`mocks_content.go`** - Posts, comments, categories, chat mocks
- **`mocks_moderation.go`** - Notifications, admin, moderator, audit mocks
- **`mocks_services.go`** - Service layer mocks

Each mock uses a **function pointer pattern** for maximum flexibility:
```go
mockRepo := &testutil.MockPostsRepo{
    GetPostFunc: func(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
        return &models.Post{ID: postID, Title: "Test"}, nil
    },
}
```

### Frontend (JavaScript/SPA)

**130 comprehensive tests** using **Vitest** with **JSDOM** environment and powerful test utilities.

```bash
# Install dependencies (first time only)
npm install

# Run tests
npm test

# Run tests in watch mode
npm run test:watch

# Generate coverage report
npm run coverage
```

#### Test Coverage by Module
- **api.js**: 100% - HTTP client wrapper
- **state.js**: 100% - State management
- **utils.js**: 100% - Utility functions
- **ReportModal.js**: 100% - Report modal component
- **UIController.js**: 98.93% - UI controller
- **BaseView.js**: 90.32% - Base view class
- **Views**: 85-100% - All page views

#### Test Utilities
Frontend tests leverage `TestUtils.js` for clean, concise test code:

```javascript
import { TestUtils } from './TestUtils.js';

// Mock API responses
TestUtils.mockAPIResponse(API, 'getPosts', { posts: [...] });

// Mock API errors
TestUtils.mockAPIError(API, 'createPost', 'Title too short');

// Mock authentication state
TestUtils.mockAuthState(state, { id: 1, username: 'testuser', role: 'admin' });

// Submit forms with one line
TestUtils.submitForm(element, '#login-form', { 
    email: 'test@example.com', 
    password: 'password' 
});
```

#### Auto-Mocking
All frontend tests use **Vitest auto-mocking** to eliminate boilerplate:
```javascript
vi.mock('../api.js');  // Automatically mocks all exports
vi.mock('../state.js');
```

### Coverage Reports
- **Frontend**: HTML coverage report generated in `coverage/` directory
- **Backend**: Use `go test -cover ./...` for coverage summary
- **Target**: Maintain 85%+ statement coverage across the codebase

### Error Handling
The application includes a **global error boundary** that catches:
- Unhandled promise rejections
- Uncaught JavaScript errors
- Displays user-friendly error messages via Toast notifications
- Logs all errors to console for debugging


---

## Features

### Secure Permission Engine
*   **Tiered RBAC (Role-Based Access Control):** Granular permissions for Admins, Moderators, and Users.
*   **Identiy Injection:** Standardized `AppHandler` architecture ensures user identity is securely injected into all handlers, eliminating context lookup boilerplate.
*   **Centralized Authorization:** A dedicated `CanManageContent` engine ensures consistent permission enforcement.
*   **Hardened Rate Limiting:** Fixed-window IP-based rate limiting (300 req/min) with intelligent static-asset exemption.
*   **HTTP Method Enforcement:** Strict validation of HTTP methods (GET/POST) at the middleware layer.

### Sophisticated Content Lifecycle
*   **Approval Workflow:** Regulated content submission where new posts/comments enter a `pending` state for staff review.
*   **Centralized Error Mapping:** Standardized backend error handling maps domain errors (SQL, validation) to consistent HTTP responses automatically.
*   **Community Reporting:** Integrated reporting system with modal-based UI and predefined report categories (irrelevant, obscene, illegal, insulting).
*   **Staff Dashboard:** Centralized hub for admins and moderators to approve content, promote users, and resolve reports.
*   **Nested Discussions:** Deeply recursive comment engine with visual threading and depth limitations.
*   **Real-time Chat:** Instant private messaging system between online users via WebSocket synchronization with typing indicators.

### Modern Minimalist Aesthetic
*   **Scoped Styling:** Separation of concerns between component-level CSS and template structure.
*   **Responsive Media:** Built-in image upload handling with server-side validation and reactive scaling.
*   **User Feedback:** Dynamic error handling and standardized layout data passing.

### Advanced User Engagement
*   **Real-time Notifications:** Users receive instant alerts for likes, dislikes, or comments on their content via WebSockets.
*   **Typing Indicators:** Live "user is typing" indicators in private chat with smooth animations and 1-second debouncing.
*   **Activity Tracking:** Dedicated views for users to track their own interaction history.
*   **Self-Correction:** Integrated editing and deletion tools for user-owned content.
*   **Notification Center:** A central hub for managing unread notifications and quick navigation.
*   **Modal-Based Interactions:** Professional modal dialogs for reporting content with dropdown-based reason selection.


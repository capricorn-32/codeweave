# Architecture Overview

## System Design

```
┌─────────────────────────────────────────────────────────────┐
│                        Frontend (React)                      │
│  - Editor UI with Monaco/CodeMirror                          │
│  - Real-time Collaboration View                              │
│  - Session Management UI                                     │
│  - State Management (Zustand)                                │
└──────────────────────┬──────────────────────────────────────┘
                       │
        ┌──────────────┴──────────────┐
        │                             │
   REST API                      WebSocket
   (HTTP)                      (Real-time)
        │                             │
┌───────▼──────────────────────────▼─────────────────────────┐
│                   Backend (Go + Gin)                        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────┐   │
│  │  API Handlers                                       │   │
│  │  - Auth (signup, signin, refresh)                  │   │
│  │  - Sessions (CRUD)                                 │   │
│  │  - Files (CRUD, version history)                   │   │
│  │  - Compilation/Execution                           │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  WebSocket Handler (Gorilla)                        │   │
│  │  - Message broadcasting                             │   │
│  │  - Collaborative editing (OT/CRDT)                 │   │
│  │  - Cursor position sharing                          │   │
│  │  - Session state synchronization                    │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │  Services                                           │   │
│  │  - Compilation Service (GCC/Clang)                │   │
│  │  - Execution Service (isolated containers)         │   │
│  │  - Version Control Service                         │   │
│  │  - Auth & JWT Management                           │   │
│  └─────────────────────────────────────────────────────┘   │
└─────┬──────────────────────────────────┬──────────────────┘
      │                                  │
      │                                  │
   Database                           Execution
  (PostgreSQL)                       Environment
      │                              (Containers)
      │
┌─────▼──────────────────────────────────────────────────────┐
│                   PostgreSQL Database                       │
├─────────────────────────────────────────────────────────────┤
│  Tables:                                                    │
│  - users (authentication & profiles)                       │
│  - sessions (collaborative sessions)                       │
│  - files (code files)                                      │
│  - session_users (many-to-many relationship)              │
│  - versions (file version history)                         │
└─────────────────────────────────────────────────────────────┘
```

## Component Architecture

### Frontend Components
```
App
├── Navbar
├── LoginPage
├── SignupPage
├── DashboardPage
│   ├── SessionCard (list)
│   └── CreateSessionModal
└── EditorPage
    ├── Sidebar
    │   ├── FileList
    │   └── CollaboratorList
    ├── CodeEditor (Monaco)
    │   ├── Controls (Compile, Run)
    │   └── Editor
    └── OutputPanel
        ├── CompileOutput
        ├── ExecutionOutput
        └── StdErr
```

### Backend Services
```
Main Server
├── Authentication Service
│   ├── JWT generation
│   ├── Password hashing
│   └── Token validation
├── Session Service
│   ├── Session CRUD
│   ├── User management
│   └── Permission control
├── File Service
│   ├── File CRUD
│   ├── Content management
│   └── Version history
├── WebSocket Service
│   ├── Connection management
│   ├── Message broadcasting
│   ├── Operational Transformation
│   └── Session state sync
├── Compilation Service
│   ├── C++ compilation (GCC)
│   ├── Python syntax check
│   └── Error reporting
└── Execution Service
    ├── Code execution (isolated)
    ├── I/O handling
    ├── Timeout management
    └── Resource limiting
```

## Data Flow

### User Registration
```
1. User submits email, password, username
2. Frontend validates input
3. Backend hashes password with bcrypt
4. Database stores user record
5. JWT tokens generated
6. Tokens returned to frontend
7. Frontend stores tokens in localStorage
```

### Collaborative Editing
```
1. User connects to WebSocket endpoint
2. Server maintains client connection
3. User edits code
4. Frontend broadcasts edit message via WebSocket
5. Server receives and validates edit
6. Server broadcasts to all other clients in session
7. All clients update their editor state
8. File content saved to database (auto-save)
```

### Code Compilation & Execution
```
1. User clicks Compile/Run
2. Frontend sends code to backend
3. Backend writes code to temporary file
4. Backend invokes compiler (GCC/Python)
5. Compiler output captured
6. Temporary files cleaned up
7. Result returned to frontend
8. Frontend displays output
```

## Real-time Synchronization Strategy

Using **Operational Transformation (OT)** for conflict resolution:

```
User A: "Hello"        User B: "World"
Initial: ""            Initial: ""
    │                      │
    ├─ insert("Hello")     │
    │                      ├─ insert("World")
    │                      │
    ├─ sends OT op  ──────▶│
                           ├─ transforms B's op
                           ├─ applies both ops
                           ├─ state: "HelloWorld"
                           │
                    ◀──────┤ sends transformed op
    ├─ applies A's op
    ├─ state: "HelloWorld"
```

## Authentication Flow

```
User                    Frontend            Backend         Database
 │                        │                    │                │
 ├─ signin request ──────▶│                    │                │
 │                        ├─ POST /auth/signin▶│                │
 │                        │                    ├─ find user ────▶│
 │                        │                    │                
 │                        │◀─ compare hash ────│
 │                        │                    ├─ generate JWT ──
 │                        │◀── tokens ─────────│
 │◀─ tokens ──────────────│
 │                        │                    │
 │ (store in localStorage)│                    │
```

## Performance Considerations

1. **WebSocket Optimization**
   - Message compression
   - Rate limiting (100 msgs/sec per user)
   - Connection pooling

2. **Database**
   - Indices on frequently queried columns
   - Connection pooling (max 20 connections)
   - Query optimization with prepared statements

3. **Frontend**
   - Code splitting
   - Lazy loading components
   - Debouncing WebSocket messages

4. **Backend**
   - Goroutine pooling for concurrent requests
   - Connection timeout management
   - Memory limits on execution

## Scalability Strategy

### Horizontal Scaling
- Multiple backend instances behind load balancer
- Sticky sessions for WebSocket connections
- Shared database for state

### Vertical Scaling
- Increase server resources (CPU, memory)
- Database query optimization
- Caching layer (Redis)

### Database Scaling
- Read replicas for scaling reads
- Connection pooling
- Partitioning by session_id if needed

## Security Measures

1. **Authentication**
   - JWT tokens (24-hour expiry)
   - Bcrypt password hashing
   - Refresh token rotation

2. **Authorization**
   - Session-level permissions
   - User membership validation
   - Role-based access control

3. **Data Protection**
   - TLS encryption in transit
   - Parameterized SQL queries (SQL injection prevention)
   - Input validation on all endpoints

4. **Code Execution**
   - Sandboxed containers
   - Resource limits (CPU, memory, time)
   - No file system access
   - Network access disabled

## Technology Decisions

### Why Go?
- High concurrency with goroutines
- Fast compilation and deployment
- Excellent standard library
- Built-in networking support

### Why React?
- Component reusability
- Large ecosystem
- Virtual DOM for performance
- Strong community support

### Why PostgreSQL?
- ACID compliance
- Excellent JSON support
- Scalability (read replicas, sharding)
- Mature and reliable

### Why WebSocket?
- Bi-directional real-time communication
- Lower latency than polling
- Native browser support
- Efficient bandwidth usage

## Disaster Recovery

1. **Database Backups**
   - Daily incremental backups
   - Weekly full backups
   - Off-site storage

2. **Code Backups**
   - Git version control
   - Image registry backups
   - Configuration backups

3. **Recovery Time Objective (RTO)**
   - Target: 1 hour

4. **Recovery Point Objective (RPO)**
   - Target: 15 minutes

## Monitoring & Observability

1. **Logging**
   - Structured logging (JSON)
   - Log aggregation (ELK stack)
   - Centralized log storage

2. **Metrics**
   - Prometheus for scraping
   - Application-level metrics
   - Infrastructure metrics

3. **Tracing**
   - Distributed request tracing
   - Error tracking (Sentry)
   - Performance profiling

4. **Alerting**
   - High error rate
   - Low availability
   - Resource exhaustion
   - Slow queries

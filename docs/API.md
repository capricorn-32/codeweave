# API Documentation

Base URL: /api/v1

## Authentication

### Sign Up
```
POST /api/v1/auth/signup
Content-Type: application/json

{
  "email": "user@example.com",
  "username": "username",
  "password": "password123"
}
```

### Sign In
```
POST /api/v1/auth/signin
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

### Get Me
```
GET /api/v1/auth/me
Authorization: Bearer <access-token>
```

### Update Me
```
PUT /api/v1/auth/me
Authorization: Bearer <access-token>

{
  "username": "new-name",
  "avatar_url": "https://..."
}
```

## Sessions

All endpoints below require:
```
Authorization: Bearer <access-token>
```

### Create Session
```
POST /api/v1/sessions
{
  "name": "My Session",
  "description": "Session description",
  "is_public": true
}
```

### List Sessions
```
GET /api/v1/sessions
```

### Global Presence
```
GET /api/v1/sessions/presence
```

### Get Session
```
GET /api/v1/sessions/:id
```

### Session Presence
```
GET /api/v1/sessions/:id/presence
```

### Update Session
```
PUT /api/v1/sessions/:id
{
  "name": "Updated Session Name",
  "description": "Updated description",
  "is_public": false
}
```

### Delete Session
```
DELETE /api/v1/sessions/:id
```

### Add Collaborator
```
POST /api/v1/sessions/:id/collaborators
{
  "email": "friend@example.com",
  "role": "editor"
}
```

### List Collaborators
```
GET /api/v1/sessions/:id/collaborators
```

## Session Files

### Create File
```
POST /api/v1/sessions/:id/files
{
  "name": "main.cpp",
  "language": "cpp",
  "content": "#include <iostream>\nint main() { return 0; }"
}
```

### List Files
```
GET /api/v1/sessions/:id/files
```

### Get File
```
GET /api/v1/sessions/:id/files/:file_id
```

### Update File
```
PUT /api/v1/sessions/:id/files/:file_id
{
  "content": "updated code"
}
```

### Delete File
```
DELETE /api/v1/sessions/:id/files/:file_id
```

### File Versions
```
GET /api/v1/sessions/:id/files/:file_id/versions
```

## Compilation

Compilation endpoints are session-scoped.

### Compile C++
```
POST /api/v1/sessions/:id/compile/cpp
{
  "code": "#include <iostream>\nint main(){ std::cout << 42; }"
}
```

### Compile Python
```
POST /api/v1/sessions/:id/compile/python
{
  "code": "print(42)"
}
```

## Contests

All contest endpoints require authorization.

### Create Contest
```
POST /api/v1/contests
{
  "title": "Weekly Contest",
  "description": "Array and string problems",
  "starts_at": "2026-03-24T12:00:00Z",
  "ends_at": "2026-03-24T14:00:00Z"
}
```

### List Contests
```
GET /api/v1/contests/upcoming
GET /api/v1/contests/ongoing
GET /api/v1/contests/mine
```

### Get Contest
```
GET /api/v1/contests/:id
```

### Delete Contest
```
DELETE /api/v1/contests/:id
```

### Create Problem
```
POST /api/v1/contests/:id/problems
Content-Type: multipart/form-data

Fields:
- problem_json: JSON payload (problem metadata + sample tests)
- hidden_tests_zip: zip containing paired files test_X and out_X
```

### List Problems
```
GET /api/v1/contests/:id/problems
```

### Get Problem
```
GET /api/v1/contests/:id/problems/:problem_id
```

### Run Sample
```
POST /api/v1/contests/:id/problems/:problem_id/run-sample
{
  "code": "function solve(nums) { return nums.map((n) => n * n); }"
}
```

### Submit Solution
```
POST /api/v1/contests/:id/problems/:problem_id/submit
{
  "code": "function solve(nums) { return nums.map((n) => n * n); }"
}
```

### List My Submissions
```
GET /api/v1/contests/:id/problems/:problem_id/submissions?limit=20
```

## WebSocket

```
GET /ws/:session_id?token=<access-token>&username=<optional>&client_id=<optional>
```

Notes:
- `token` query param is required.
- Server validates token and attaches user identity to the socket.

## Health

```
GET /health
```

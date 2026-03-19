# API Documentation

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

Response 201:
{
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "username": "username",
    "created_at": "2024-03-18T...",
    "updated_at": "2024-03-18T..."
  },
  "access_token": "jwt-token",
  "refresh_token": "jwt-token"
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

Response 200:
{
  "user": {...},
  "access_token": "jwt-token",
  "refresh_token": "jwt-token"
}
```

## Sessions

All session endpoints require Authorization header:
```
Authorization: Bearer <access-token>
```

### Create Session
```
POST /api/v1/sessions
{
  "title": "My Session",
  "description": "Session description"
}

Response 201:
{
  "id": "session-uuid"
}
```

### List Sessions
```
GET /api/v1/sessions

Response 200:
[
  {
    "id": "uuid",
    "owner_id": "uuid",
    "title": "My Session",
    "description": "...",
    "permission_level": "edit",
    "created_at": "...",
    "updated_at": "..."
  }
]
```

### Get Session
```
GET /api/v1/sessions/:id

Response 200:
{
  "id": "uuid",
  "owner_id": "uuid",
  "title": "...",
  "users": [
    {
      "id": "uuid",
      "email": "...",
      "username": "..."
    }
  ]
}
```

### Update Session
```
PUT /api/v1/sessions/:id
{
  "title": "New title",
  "description": "New description"
}
```

### Delete Session
```
DELETE /api/v1/sessions/:id
```

### Join Session
```
POST /api/v1/sessions/:id/join
```

## Files

### Create File
```
POST /api/v1/sessions/:id/files
{
  "filename": "main.cpp",
  "language": "cpp",
  "content": "#include <iostream>\\nint main() {...}"
}

Response 201:
{
  "id": "file-uuid"
}
```

### List Files
```
GET /api/v1/sessions/:id/files

Response 200:
[
  {
    "id": "uuid",
    "session_id": "uuid",
    "filename": "main.cpp",
    "language": "cpp",
    "content": "...",
    "created_at": "...",
    "updated_at": "...",
    "created_by": "uuid"
  }
]
```

### Get File
```
GET /api/v1/files/:id
```

### Update File
```
PUT /api/v1/files/:id
{
  "content": "updated code"
}
```

### Delete File
```
DELETE /api/v1/files/:id
```

## Compilation & Execution

### Compile
```
POST /api/v1/compile
{
  "file_id": "uuid",
  "code": "code string"
}

Response 200:
{
  "success": true,
  "output": "compilation output",
  "error": null,
  "exec_time": 0.5,
  "mem_usage": 1024
}
```

### Execute
```
POST /api/v1/execute
{
  "file_id": "uuid",
  "input": "stdin input"
}

Response 200:
{
  "success": true,
  "stdout": "program output",
  "stderr": "error output",
  "exec_time": 0.2,
  "mem_usage": 2048
}
```

## WebSocket

### Connect
```
GET /ws?session_id=<uuid>&user_id=<uuid>

Upgrade to WebSocket
```

### Send Message
```json
{
  "type": "edit",
  "session_id": "uuid",
  "user_id": "uuid",
  "file_id": "uuid",
  "timestamp": 1710768000,
  "payload": {
    "position": 10,
    "content": "new code",
    "deleted": 0
  }
}
```

### Receive Messages
```json
{
  "type": "edit|cursor|join|leave",
  "session_id": "uuid",
  "user_id": "uuid",
  "timestamp": 1710768000,
  "payload": {...}
}
```

## Version History

### Get Versions
```
GET /api/v1/files/:id/versions

Response 200:
[
  {
    "id": "uuid",
    "file_id": "uuid",
    "version_number": 1,
    "created_at": "...",
    "created_by": "uuid"
  }
]
```

### Create Version
```
POST /api/v1/files/:id/versions

Response 201:
{
  "id": "version-uuid"
}
```

### Get Specific Version
```
GET /api/v1/files/:id/versions/:version

Response 200:
{
  "id": "uuid",
  "file_id": "uuid",
  "content": "code at this version",
  "version_number": 1,
  "created_at": "...",
  "created_by": "uuid"
}
```

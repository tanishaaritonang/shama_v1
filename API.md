# DOTS SHAMA API Documentation

## Base URL
```
http://localhost:8000/api/v1
```

## Authentication

All endpoints except `/auth/register` and `/auth/login` require JWT authentication.

### Authentication Header
```
Authorization: Bearer <token>
```

---

## Endpoints

### 1. Authentication

#### Register
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}

Response (201 Created):
{
  "message": "success",
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}

Response (200 OK):
{
  "message": "success",
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

---

### 2. Tasks (Kanban Board)

#### Create Task
```http
POST /api/v1/tasks
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Implement feature X",
  "description": "Description of the task",
  "status": "TODO"  // Optional: TODO, DOING, DONE
}

Response (201 Created):
{
  "message": "success",
  "data": {
    "id": 1,
    "title": "Implement feature X",
    "description": "Description of the task",
    "status": "TODO",
    "user_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### List Tasks
```http
GET /api/v1/tasks
Authorization: Bearer <token>

Response (200 OK):
{
  "message": "success",
  "data": [
    {
      "id": 1,
      "title": "Implement feature X",
      "description": "Description of the task",
      "status": "TODO",
      "user_id": 1,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

#### Get Task by ID
```http
GET /api/v1/tasks/:id
Authorization: Bearer <token>

Response (200 OK):
{
  "message": "success",
  "data": {
    "id": 1,
    "title": "Implement feature X",
    "description": "Description of the task",
    "status": "TODO",
    "user_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### Update Task
```http
PATCH /api/v1/tasks/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Updated task title",
  "description": "Updated description",
  "status": "DOING"
}

Response (200 OK):
{
  "message": "success",
  "data": {
    "id": 1,
    "title": "Updated task title",
    "description": "Updated description",
    "status": "DOING",
    "user_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 3. Workflows

#### Create Workflow
```http
POST /api/v1/workflows
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "Approval Request",
  "description": "Please approve this request"
}

Response (201 Created):
{
  "message": "success",
  "data": {
    "id": 1,
    "title": "Approval Request",
    "description": "Please approve this request",
    "status": "PENDING",
    "user_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### List Workflows
```http
GET /api/v1/workflows
Authorization: Bearer <token>

Response (200 OK):
{
  "message": "success",
  "data": [
    {
      "id": 1,
      "title": "Approval Request",
      "description": "Please approve this request",
      "status": "PENDING",
      "user_id": 1,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

#### Get Workflow by ID
```http
GET /api/v1/workflows/:id
Authorization: Bearer <token>

Response (200 OK):
{
  "message": "success",
  "data": {
    "id": 1,
    "title": "Approval Request",
    "description": "Please approve this request",
    "status": "PENDING",
    "user_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### Approve Workflow
```http
PATCH /api/v1/workflows/:id/approve
Authorization: Bearer <token>

Response (200 OK):
{
  "message": "success",
  "data": {
    "id": 1,
    "title": "Approval Request",
    "description": "Please approve this request",
    "status": "APPROVED",
    "user_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### Reject Workflow
```http
PATCH /api/v1/workflows/:id/reject
Authorization: Bearer <token>

Response (200 OK):
{
  "message": "success",
  "data": {
    "id": 1,
    "title": "Approval Request",
    "description": "Please approve this request",
    "status": "REJECTED",
    "user_id": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### 4. Chat (WebSocket)

#### WebSocket Connection
```
ws://localhost:8000/api/v1/ws/chat?channel=general&name=John
```

Query Parameters:
- `channel`: Channel name (default: "general")
- `name`: User display name

#### Send Message (WebSocket)
```json
{
  "content": "Hello, world!"
}
```

#### Receive Message (WebSocket)
```json
{
  "content": "Hello, world!",
  "channel": "general",
  "user_id": 1,
  "name": "John"
}
```

---

### 5. Files

#### Upload File
```http
POST /api/v1/files
Authorization: Bearer <token>
Content-Type: multipart/form-data

file: <file>

Response (201 Created):
{
  "message": "success",
  "data": {
    "id": 1,
    "name": "document.pdf",
    "size": 102400,
    "mime_type": "application/pdf"
  }
}
```

#### List Files
```http
GET /api/v1/files
Authorization: Bearer <token>

Response (200 OK):
{
  "message": "success",
  "data": [
    {
      "id": 1,
      "name": "document.pdf",
      "size": 102400,
      "mime_type": "application/pdf"
    }
  ]
}
```

#### Get File (View)
```http
GET /api/v1/files/:id
Authorization: Bearer <token>

Response: Returns the file content
```

#### Download File
```http
GET /api/v1/files/:id/download
Authorization: Bearer <token>

Response: Returns the file as attachment
```

---

### 6. Health Check

```http
GET /health

Response (200 OK):
{
  "message": "status UP"
}
```

---

## Error Responses

### 400 Bad Request
```json
{
  "message": "input validation error",
  "errors": [
    {
      "field": "email",
      "message": "email is required"
    }
  ]
}
```

### 401 Unauthorized
```json
{
  "message": "unauthorized"
}
```

### 404 Not Found
```json
{
  "message": "route not found"
}
```

### 405 Method Not Allowed
```json
{
  "message": "method not allowed"
}
```

### 500 Internal Server Error
```json
{
  "message": "currently our server is facing unexpected error, please try again later"
}
```

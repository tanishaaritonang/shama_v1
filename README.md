# 🚀 DOTS SHAMA — Modular Monolith System

A productivity web application inspired by Trello + Slack + Google Drive (lite), built using a **Modular Monolith architecture**.

---

# 🧱 Architecture

* Modular Monolith (NOT microservices)
* Clear separation per domain/module
* Scalable for future microservice migration

---

# 🛠️ Tech Stack

## Backend

* Go (1.22+)
* Gin (HTTP framework)

## Database

* PostgreSQL
* pgx (driver)
* sqlc (type-safe query generator)
* golang-migrate (database migration)

## Realtime

* WebSocket (native Go / Gorilla)

## Auth

* JWT (JSON Web Token)

## Frontend

* React (Vite)
* Tailwind CSS
* Zustand (optional)

## Dev Tools

* Air (live reload)
* Viper (config)
* Zerolog (logging)

## Infrastructure

* Docker
* Docker Compose

---

# 📁 Project Structure

backend/
├── cmd/
│   └── main.go
├── internal/
│   ├── auth/
│   ├── user/
│   ├── task/
│   ├── workflow/
│   ├── chat/
│   ├── file/
│   └── shared/
├── db/
│   ├── migrations/
│   ├── query/
│   ├── schema.sql
│   └── sqlc.yaml
├── pkg/

---

# 🎯 Core Features

## 1. Authentication

* Register
* Login (JWT)
* Middleware protection

## 2. Task Management (Kanban)

* Create task
* Update status (TODO / DOING / DONE)
* List tasks

## 3. Workflow Approval

* Submit workflow
* Approve / Reject
* Status tracking

## 4. Chat (Realtime)

* WebSocket connection
* Channel-based messaging
* Store messages in DB

## 5. File Management

* Upload file
* List files
* Download file

---

# 🗄️ Database Design (Initial Tables)

* users
* tasks
* workflows
* messages
* files

---

# ⚙️ Requirements for Code Generation

## 1. Backend Setup

* Initialize Go module
* Setup Gin server
* Setup PostgreSQL connection using pgx
* Setup config using Viper
* Setup logging using Zerolog

---

## 2. Database

### Migration

* Use golang-migrate
* Create initial schema for all tables

### sqlc

* Define queries inside `/db/query`
* Generate type-safe Go code

---

## 3. Module Implementation

### Auth Module

* POST /register
* POST /login
* JWT generation & validation middleware

---

### Task Module

* POST /tasks
* GET /tasks
* PATCH /tasks/:id

---

### Workflow Module

* POST /workflows
* GET /workflows
* PATCH /workflows/:id/approve
* PATCH /workflows/:id/reject

---

### Chat Module

* WebSocket endpoint: /ws
* Support:

  * join channel
  * send message
  * broadcast message
* Persist messages using sqlc

---

### File Module

* POST /upload
* GET /files
* GET /files/:id
* Store files locally (no cloud for now)

---

# 🧩 Coding Rules

* Follow clean architecture:

  * handler (HTTP layer)
  * service (business logic)
  * repository (sqlc layer)

* DO NOT mix logic between modules

* All DB access MUST go through sqlc

* Keep code simple and readable

---

# 🔐 Authentication Rules

* Use JWT
* Protect all endpoints except:

  * /register
  * /login

---

# 🔄 Realtime Rules

* Use WebSocket (NOT polling)
* Each user joins a channel (room-based chat)
* Messages must be stored in database

---

# 🐳 Docker Setup

Create docker-compose with:

* backend
* postgres

Backend must:

* connect to postgres
* run migration automatically

---

# ▶️ Run Instructions

## Development

1. Start services:
   docker-compose up --build

2. Run backend (if not auto):
   go run cmd/main.go

---

## sqlc generate

sqlc generate

---

## Run migration

migrate -path db/migrations -database "<DB_URL>" up

---

# 🧪 Testing (Basic)

* Use Postman / curl
* Test:

  * auth
  * CRUD tasks
  * websocket connection

---

# 🚀 Deliverables

The generated project must include:

* Fully working backend
* Modular structure
* sqlc integration
* Migration system
* WebSocket chat
* JWT authentication

---

# 🎯 Goal

Build a **production-ready modular monolith backend** that is:

* Simple
* Scalable
* Maintainable
* Ready for future expansion

---

# 🔥 Notes

Focus on:

* clarity > complexity
* working system > perfect system
* modularity > overengineering

---

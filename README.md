# Organizational Structure API

Backend service for managing organizational structure with departments and employees.

## Stack

* Go (net/http)
* GORM
* PostgreSQL
* Goose (migrations)
* Docker / docker-compose

---

## Project Structure

```
cmd/app                - application entrypoint
internal/handler       - HTTP handlers (net/http)
internal/service       - business logic layer
internal/repository    - database access layer
internal/model         - GORM models
internal/config        - environment configuration
internal/dto           - data transfer objects
internal/routs         - routs
migrations             - database migrations (goose)
Dockerfile             - application build
compose.yml            - infrastructure setup
```

---

## How to Run

### 1. Clone repository

```bash
git clone <repo-url>
cd <repo>
```

### 2. Create environment file

Create `.env` in project root:

```env
APP_PORT=8080

DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=org_db
DB_SSLMODE=disable
```

### 3. Run application

```bash
docker compose up --build
```

This will start:

* PostgreSQL
* API service
* migrations service

### 4. Run tests

The project includes unit tests for service layer logic.

```bash
go test ./...
```

---

## Logging

The project uses structured logging based on Go `log/slog`.

### Logger setup

A single shared logger instance is created in `main.go` and injected into:
- HTTP middleware (request/response logging)
- service layer

### Logging layers

* **Middleware level**
  - HTTP request logging (method, path, status, duration)
  - panic recovery logging

* **Service level**
  - business events (create/update/delete operations)
  - infrastructure errors with context
  - important state changes

---

## Migrations (Goose)

Migrations are executed automatically on startup when running docker-compose up in a separate docker migration container.

---

## API Endpoints

### Departments

#### Create department

```
POST /departments/
```

Request:

```json
{
  "name": "Backend",
  "parent_id": null
}
```

---

#### Get department tree

```
GET /departments/{id}?depth=1
```

---

#### Update department

```
PATCH /departments/{id}
```

Request:

```json
{
  "name": "New Name",
  "parent_id": 2
}
```

---

#### Delete department

```
DELETE /departments/{id}?mode=cascade|reassign&reassign_to_department_id=1
```

---

### Employees

#### Create employee

```
POST /departments/{id}/employees/
```

Request:

```json
{
  "full_name": "John Doe",
  "position": "Backend Engineer",
  "hired_at": "2024-01-01"
}
```

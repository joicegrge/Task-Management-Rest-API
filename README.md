# Task Management REST API

A simple RESTful Task Management API built with Go and the Gin framework. It demonstrates CRUD operations, JSON binding and validation, custom request logging, and in-memory task storage.

## Features

- Create, retrieve, update, and delete tasks
- JSON request binding and title validation
- Custom request logging middleware
- Appropriate HTTP status codes and error handling
- In-memory task storage (data resets when the application stops)

## Technologies

- **Language:** Go
- **Framework:** Gin
- **Storage:** In-memory Go slice
- **API testing:** Postman
- **Version control:** Git

## Project structure

```text
Task_Management_App/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── middleware/
│   │   └── logger.go
│   └── task/
│       ├── task.go
│       ├── store.go
│       └── handler.go
├── go.mod
├── go.sum
└── README.md
```

| File | Purpose |
|---|---|
| `cmd/api/main.go` | Creates the Gin router, registers middleware and API routes, and starts the server. |
| `internal/task/task.go` | Defines the `Task` model. |
| `internal/task/store.go` | Holds the in-memory task slice and the increasing ID counter. |
| `internal/task/handler.go` | Implements the task CRUD handlers. |
| `internal/middleware/logger.go` | Implements custom request logging middleware. |

## Task model

| Field | Type | Description |
|---|---|---|
| `ID` | Integer | Unique task identifier assigned by the API. |
| `Title` | String | Required task title with a minimum length of three characters. |
| `Description` | String | Task description. |
| `Completed` | Boolean | Indicates whether the task is complete. |

Example task:

```json
{
  "id": 1,
  "title": "Learn Go",
  "description": "Learn Go programming fundamentals",
  "completed": false
}
```

## Getting started

### Prerequisites

- Go
- Postman (optional, for API requests)
- Git (optional)

### Run the application

Clone the repository and enter its directory:

```bash
git clone <YOUR_GITHUB_REPOSITORY_URL>
cd Task_Management_App
```

Download dependencies and start the server:

```bash
go mod tidy
go run ./cmd/api
```

The server listens at `http://localhost:8080`.

## API

Base URL: `http://localhost:8080/api/v1`

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/tasks` | Retrieve all tasks. |
| `GET` | `/tasks/:id` | Retrieve a task by ID. |
| `POST` | `/tasks` | Create a task. |
| `PUT` | `/tasks/:id` | Replace a task's title, description, and completion status. |
| `DELETE` | `/tasks/:id` | Delete a task. |

### Get all tasks

```http
GET /api/v1/tasks
```

Returns `200 OK` and a JSON array. When there are no tasks, the response is `[]`.

### Get a task by ID

```http
GET /api/v1/tasks/1
```

Returns `200 OK` and the matching task. An invalid ID returns `400 Bad Request`; an ID without a matching task returns `404 Not Found`.

### Create a task

```http
POST /api/v1/tasks
Content-Type: application/json

{
  "title": "Learn Gin",
  "description": "Understand Gin and REST APIs",
  "completed": false
}
```

Returns `201 Created` and the task with its automatically assigned ID. The title is required and must contain at least three characters. Invalid JSON or validation errors return `400 Bad Request`.

### Update a task

```http
PUT /api/v1/tasks/1
Content-Type: application/json

{
  "title": "Learn Gin Framework",
  "description": "Build REST APIs using Gin",
  "completed": true
}
```

Returns `200 OK` and the updated task. The task ID in the URL selects the task; the original ID is preserved. The same title validation as create applies.

### Delete a task

```http
DELETE /api/v1/tasks/1
```

Returns `204 No Content` with no response body. An invalid ID returns `400 Bad Request`; a task that does not exist returns `404 Not Found`.

## HTTP status codes

| Status | Meaning |
|---|---|
| `200 OK` | Request succeeded, including retrieval or update. |
| `201 Created` | A task was created. |
| `204 No Content` | A task was deleted; no body is returned. |
| `400 Bad Request` | The ID, JSON, or task title is invalid. |
| `404 Not Found` | No task exists with the requested ID. |

## Request logging

The custom middleware logs the HTTP method and URL of each incoming request using Go's standard `log` package. It calls Gin's `c.Next()` to continue through the request chain. The router uses `gin.Default()`, so Gin's built-in Logger and Recovery middleware are also enabled.

Example custom log output:

```text
2026/12/03 13:47:34 Method: GET, URL: /api/v1/tasks
```

## Build and verification

Format the Go source files and build the project:

```bash
gofmt -w ./cmd ./internal
go build ./...
```

Run the Go tests, if tests have been added:

```bash
go test ./...
```

The API uses an in-memory slice. Tasks are temporary and are cleared when the application restarts.

## Learning outcomes

- Go project structure and packages
- Gin routing and REST API development
- CRUD operations and path parameters
- JSON binding, validation, and HTTP status codes
- Custom middleware
- In-memory data management
- API testing with Postman

## Screenshots 

<img width="1600" height="847" alt="image" src="https://github.com/user-attachments/assets/8da5b7c9-0d98-465b-af9a-6c609db62734" />

<img width="1600" height="847" alt="image" src="https://github.com/user-attachments/assets/22e6d3ae-81ad-4054-af77-ec0b5067ae6c" />

<img width="1600" height="852" alt="WhatsApp Image 2026-12-03 at 2 02 55 PM" src="https://github.com/user-attachments/assets/5b3f76d2-b395-4b39-ab38-a60b8d1df602" />

<img width="1600" height="852" alt="WhatsApp Image 2026-12-03 at 2 06 04 PM" src="https://github.com/user-attachments/assets/bce8a204-5755-4c14-a082-33cfc5f739ac" />

<img width="1600" height="847" alt="WhatsApp Image 2026-12-03 at 2 07 10 PM" src="https://github.com/user-attachments/assets/d7d0afc7-4b77-4d04-95aa-085fa2cfb400" />



## Author

**Joice George**

- GitHub: [joicegrge](https://github.com/joicegrge)
- Portfolio: [joice-portfolio.onrender.com](https://joice-portfolio.onrender.com/)

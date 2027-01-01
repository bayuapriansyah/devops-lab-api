# DevOps Lab API

A Go REST API project built to practice DevOps engineering,
containerization, and CI/CD automation.

## Tech Stack

- Go 1.25.1
- Docker
- GitHub Actions
- Docker Hub

## Features

- Health check endpoint
- Create tasks
- List tasks
- Input validation
- Automated unit testing
- Multi-stage Docker build
- Non-root container execution

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/healthz` | Application health check |
| GET | `/api/v1/tasks` | List all tasks |
| POST | `/api/v1/tasks` | Create a new task |

## Run Locally

```bash
go run ./cmd/api
```

The API runs on port `8080` by default.

## Run Tests

```bash
go test -v ./...
go vet ./...
go build ./...
```

## Run with Docker

Build the image:

```bash
docker build -t devops-lab-api:local .
```

Run the container:

```bash
docker run -d \
  --name devops-lab-api \
  -p 8080:8080 \
  --read-only \
  --cap-drop=ALL \
  --security-opt=no-new-privileges \
  --pids-limit=100 \
  devops-lab-api:local
```

Test the API:

```bash
curl http://localhost:8080/healthz
```

## Learning Objectives

This project is part of a hands-on DevOps learning journey,
covering:

- Git and GitHub
- Docker and containerization
- GitHub Actions
- Continuous Integration
- Continuous Delivery
- Docker Hub image publishing
- Deployment and automation

## Note

Tasks are currently stored in application memory and will
be reset when the application restarts.

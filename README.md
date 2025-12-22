# Go Todo API - Containerized RESTful Service

![Go Version](https://img.shields.io/badge/Go-1.23-blue)
![Docker](https://img.shields.io/badge/Docker-Enabled-2496ED)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-336791)
![License](https://img.shields.io/badge/License-MIT-green)

A robust, containerized REST API for managing tasks, built with **Golang** following **Clean Architecture** principles. This project demonstrates the implementation of a microservice-ready backend connected to a PostgreSQL database, fully orchestrated using **Docker Compose**.

## 🚀 Key Features

* **RESTful API:** Full CRUD operations for task management.
* **Clean Architecture:** Separation of concerns (Handlers, Models, Repository layers).
* **Database Persistence:** Integrated with **PostgreSQL** using **GORM**.
* **Containerization:**
    * **Multi-stage Docker builds** for optimized, lightweight images (~20MB).
    * **Docker Compose** for one-command orchestration of App and DB.
* **Configuration:** Environment variable management for database connections.

## 🛠 Tech Stack

* **Language:** Golang (v1.23)
* **Database:** PostgreSQL (v15-alpine)
* **ORM:** GORM
* **Containerization:** Docker & Docker Compose
* **Tooling:** Postman/cURL for testing

## 📂 Project Structure

```bash
go-todo-api/
├── handlers/       # HTTP Transport layer (Requests handling)
├── models/         # Core Domain models (Data structures)
├── repository/     # Data Access layer (Database interaction)
├── Dockerfile      # Multi-stage build definition
├── docker-compose.yml # Infrastructure as Code (Services orchestration)
├── go.mod          # Dependency management
└── main.go         # Entry point & Wiring
```
# 🐳 Getting Started (DevOps Mode)
The easiest way to run this application is using Docker. You don't need Go or PostgreSQL installed on your machine.

Prerequisites
Docker Desktop installed and running.

Installation & Running
1. Clone the repository:
```
git clone [https://github.com/Hoale66P1/go-todo-api.git](https://github.com/Hoale66P1/go-todo-api.git)
cd go-todo-api
```
2. Start services with Docker Compose: This command will build the Go image and start both the App and Database containers.
```
docker compose up --build
```
3. Verify the application: The server will start at http://localhost:8080. API Endpoints:

- GET /tasks/ - List all tasks

- POST /tasks/ - Create a new task

🧪 Testing the API
You can import the collection into Postman or use cURL:

# Create a Task:
```
curl -X POST http://localhost:8080/tasks/ \
     -H "Content-Type: application/json" \
     -d '{"title": "Learn DevOps", "done": false}'
```
# Get All Tasks:
```
curl http://localhost:8080/tasks/
```
# 🏗 Architecture & DevOps Highlights
This project focuses on operational excellence:
1. Optimization: The Dockerfile uses a multi-stage build process.

- Stage 1 (Builder): Uses golang:1.23-alpine to compile the binary.

- Stage 2 (Runner): Uses a minimal alpine image to run the binary.

- Result: A secure, tiny production image containing only the executable.

2. Infrastructure as Code (IaC): The docker-compose.yml defines the entire environment (Network, Volumes, Services), ensuring the application works consistently across Development, Staging, and Production.

# 🔜 Future Roadmap
- [ ] Add CI/CD Pipeline (GitHub Actions) for automated testing and building.

- [ ] Deploy to a Kubernetes Cluster (MiniKube/K3s).

- [ ] Add Monitoring/Logging (Prometheus & Grafana).

- [ ] Implement Swagger/OpenAPI documentation.

# Created by 
👤GitHub: @Hoale66P1
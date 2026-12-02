# Go CoffeeShop — From Scratch

![Language](https://img.shields.io/badge/Language-Go-00ADD8?logo=go&logoColor=white)
![Status](https://img.shields.io/badge/Status-In%20Progress-orange)
![Progress](https://img.shields.io/badge/Progress-2%2F90-blue)
![Learning](https://img.shields.io/badge/Learning-In%20Public-success)

## Overview

This repository documents my journey of learning Golang by rebuilding a coffee shop management system from scratch.

The project is inspired by [thangchung/go-coffeeshop](https://github.com/thangchung/go-coffeeshop).

Instead of copying the original implementation, I incrementally build the application through 90 structured, hands-on lessons, starting with Go fundamentals and progressing toward a distributed, event-driven microservices architecture.

## Learning Objectives

- Master Go syntax and core programming concepts.
- Understand Go memory management and concurrency.
- Build scalable backend applications.
- Design RESTful and gRPC APIs.
- Implement Clean Architecture and Domain-Driven Design.
- Build event-driven microservices using RabbitMQ.
- Integrate PostgreSQL and SQLC.
- Apply DevOps, security, testing, and observability practices.
- Understand real-world distributed system design.

## Target Architecture

```mermaid
flowchart TD
    Web[Web Application] --> Gateway[gRPC Gateway]

    Gateway --> Product[Product Service]
    Gateway --> Counter[Counter Service]

    Counter --> Product
    Counter --> MQ[RabbitMQ]
    Counter --> DB[(PostgreSQL)]

    MQ --> Barista[Barista Service]
    MQ --> Kitchen[Kitchen Service]

    Barista --> MQ
    Kitchen --> MQ

    Barista --> BDB[(Barista Database)]
    Kitchen --> KDB[(Kitchen Database)]
```

> This diagram represents the planned target architecture, not the current implementation.

## Technology Stack

| Category | Technology |
|---|---|
| Programming Language | Golang |
| HTTP Framework | Echo |
| API Communication | REST, gRPC, Protocol Buffers |
| Database | PostgreSQL |
| Data Access | database/sql, SQLC |
| Message Broker | RabbitMQ |
| Architecture | Clean Architecture, DDD |
| Design Patterns | Repository, Dependency Injection, Saga |
| Frontend | Alpine.js |
| Containerization | Docker, Docker Compose |
| Infrastructure | Terraform, Nomad, Consul, Vault |
| Observability | Prometheus, OpenTelemetry |
| Testing | Go Testing, Testify |
| CI/CD | GitHub Actions |

The technologies above are planned and will be introduced progressively throughout the project.

## Learning Roadmap

| Module | Topic | Lessons | Status |
|---|---|---:|---|
| 00 | Project Initialization | 2 | In Progress |
| 01 | Go Fundamentals | 14 | Pending |
| 02 | HTTP and REST API | 8 | Pending |
| 03 | Product Service | 10 | Pending |
| 04 | Software Architecture | 8 | Pending |
| 05 | Counter Service | 10 | Pending |
| 06 | Event-Driven Architecture | 8 | Pending |
| 07 | Barista and Kitchen Services | 8 | Pending |
| 08 | API Gateway and Frontend | 6 | Pending |
| 09 | Infrastructure and Deployment | 8 | Pending |
| 10 | Testing, Security and Observability | 8 | Pending |
| | **Total** | **90** | |

## Learning Progress

**Current milestone:** CoffeeShop Console Application

- [x] Lesson 01 — Project Initialization
- [x] Lesson 02 — Data Types and Operators
- [ ] Lesson 03 — Struct and Data Modeling
- [ ] Lesson 04 — Pointer and Memory
- [ ] Lesson 05 — Functions
- [ ] Lesson 06 — Method Receivers
- [ ] Lesson 07 — Slices
- [ ] Lesson 08 — Maps
- [ ] Lesson 09 — Control Flow
- [ ] Lesson 10 — Error Handling

## Project Structure

```text
go-coffeeshop-from-scratch/
├── .gitignore
├── README.md
├── go.mod
└── main.go
```

The project structure will evolve as new features and architectural components are introduced.

## Getting Started

### Prerequisites

- Go
- Git

### Run the Application

```bash
go run .
```

### Format Source Code

```bash
go fmt ./...
```

### Static Analysis

```bash
go vet ./...
```

### Build

```bash
go build -o coffeeshop .
```

### Run the Binary

```bash
./coffeeshop
```

## Learning Workflow

Each lesson follows an incremental development process:

1. Understand the business requirements.
2. Learn the required Go concepts.
3. Implement the functionality.
4. Run and verify the application.
5. Review and improve the implementation.
6. Commit and tag the completed lesson.

## Commit Convention

This project follows Conventional Commits with lesson-based scopes.

```text
<type>(lesson-XX): <description>
```

Examples:

```text
feat(lesson-01): initialize coffeeshop project
feat(lesson-02): implement order checkout
feat(lesson-03): define product model
```

Each completed lesson is associated with a Git tag.

```bash
git tag -l
```

Compare implementations between lessons:

```bash
git diff lesson-01 lesson-02
```

## References

- [Original Go-CoffeeShop Repository](https://github.com/thangchung/go-coffeeshop)
- [Official Go Documentation](https://go.dev/doc/)
- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Standard Library](https://pkg.go.dev/std)

## Acknowledgements

Special thanks to [thangchung](https://github.com/thangchung) for the original Go-CoffeeShop project and its architectural inspiration.

This repository is an independent educational reimplementation created for learning purposes.

## License

See the LICENSE file for details.
# 🏦 Split Expense System - Microservices Core

A robust, high-performance microservices architecture designed to handle complex expense splitting and balance management. Built with **Go**, **gRPC**, and **Go-kit**, this system provides a scalable solution for managing group expenses and financial settlements.

---

## ⚡ Key Features

- **🔐 Scalable Authentication**: JWT-based secure authentication service.
- **👥 Dynamic Group Management**: Create groups and manage memberships using dedicated group operations.
- **💰 Advanced Expense Splitting**: Supports multiple split types including **EQUAL** and **EXACT** amount distributions.
- **📊 Real-time Balances**: Instant calculation of "who owes whom" within a group.
- **📡 gRPC Communication**: Optimized inter-service communication using Protocol Buffers.
- **🗄️ Isolated Databases**: True microservices pattern with separate PostgreSQL databases for each service.

---

## 🏗️ Architecture Overview

The system follows a clean microservices architecture where each service is responsible for its own business logic and data persistence.

```mermaid
graph TD
    subgraph "External Clients"
        Client[gRPC Clients / Frontend]
    end

    subgraph "Microservices Layer"
        AuthSvc["🔐 Auth Service (Port: 50050)"]
        GroupSvc["👥 Group Service (Port: 50051)"]
        ExpenseSvc["💰 Expense Service (Port: 50052)"]
    end

    subgraph "Data Persistence"
        AuthDB[(PostgreSQL: split_auth)]
        GroupDB[(PostgreSQL: split_group)]
        ExpenseDB[(PostgreSQL: split_expense)]
    end

    Client -->|gRPC| AuthSvc
    Client -->|gRPC| GroupSvc
    Client -->|gRPC| ExpenseSvc

    AuthSvc --> AuthDB
    GroupSvc --> GroupDB
    ExpenseSvc --> ExpenseDB

    ExpenseSvc -->|Internal gRPC| GroupSvc
```

---

## 🛠️ Tech Stack

- **Language**: [Go (Golang)](https://golang.org/)
- **Microservices Framework**: [Go-kit](https://gokit.io/)
- **Communication Protocol**: [gRPC](https://grpc.io/) / [Protobuf](https://developers.google.com/protocol-buffers)
- **Database (ORM)**: [GORM](https://gorm.io/)
- **Database (Engine)**: [PostgreSQL](https://www.postgresql.org/)
- **Security**: JWT (JSON Web Tokens) & Golang Crypto

---

## 📂 Project Structure

```text
split-expense-system/
├── auth-service/           # User authentication & token management
├── expense-service/        # Expense processing & balance logic
├── group-service/          # Group data & membership management
├── proto/                  # Shared gRPC & Protobuf definitions
└── go.mod                  # Main module configuration
```

---

## 🚀 Getting Started

### Prerequisites

- **Go**: v1.20+
- **PostgreSQL**: v14+
- **Protobuf Compiler (`protoc`)**: For updating gRPC definitions

### Database Setup

1. Ensure PostgreSQL is running.
2. Create the required databases:
   ```sql
   CREATE DATABASE split_auth;
   CREATE DATABASE split_group;
   CREATE DATABASE split_expense;
   ```
3. The services use the following credentials (configurable in `internal/db/db.go`):
   - **User**: `postgres`
   - **Password**: `466450`

### Running the Services

Open three terminal windows and run each service independently:

**1. Auth Service**
```bash
cd auth-service
go run cmd/main.go
```

**2. Group Service**
```bash
cd group-service
go run cmd/main.go
```

**3. Expense Service**
```bash
cd expense-service
go run cmd/main.go
```

---

## 📑 API Reference

### Auth Service (`:50050`)
| RPC | Purpose |
| :--- | :--- |
| `Signup` | Register a new user |
| `Login` | Authenticate and receive a JWT token |

### Group Service (`:50051`)
| RPC | Purpose |
| :--- | :--- |
| `CreateGroup` | Create a new split-expense group |
| `AddMember` | Add a user to an existing group |
| `ListMembers` | List all participants in a group |
| `GetGroup` | Retrieve group metadata |

### Expense Service (`:50052`)
| RPC | Purpose |
| :--- | :--- |
| `AddExpense` | Log a payment (Equal or Exact split) |
| `GetBalance` | Calculate net balances between group members |

---

*Developed with ❤️ as a core microservices infrastructure.*

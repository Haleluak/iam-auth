# IAM Core API

A modern Identity and Access Management (IAM) service built with Go, designed to orchestrate complex authentication flows and manage organizations using Keycloak as the primary identity provider.

## 🚀 Overview

`iam-auth` acts as a specialized backend-for-frontend (BFF) and orchestration layer. It simplifies the integration with Keycloak by providing high-level abstractions for organization management, identity brokering, and multiple authentication strategies (Password, OAuth2/OIDC with PKCE, and OTP).

## ✨ Features

-   **Multi-Strategy Authentication**:
    -   **Password**: Direct authentication against Keycloak realms.
    -   **OAuth2 / OIDC**: Built-in support for PKCE with secure `HttpOnly` cookie handling.
    -   **OTP (One-Time Password)**: Integrated flow for email-based login.
-   **Organization Management**: Automated creation and configuration of Keycloak realms, clients, and identity providers for corporate environments.
-   **Identity Brokering**: Seamless integration with external IDPs via corporate brokering patterns.
-   **Modern Stack**: Built with Go 1.25, Gin Gonic, and GORM.
-   **Container Ready**: Fully dockerized with `docker-compose` support.

## 🏗 Project Structure

```text
.
├── cmd/server           # Application entry point
├── iam-core-ui/         # Frontend dashboard (React/Vite)
├── internal/
│   ├── config/          # Environment-based configuration
│   ├── features/        # Business logic categorized by domain
│   │   ├── authsvc      # Authentication strategies & handlers
│   │   ├── identity     # User & identity management
│   │   ├── organization # Realm & Org orchestration
│   │   └── system       # System-level operations
│   ├── middleware/      # Gin middlewares (Logging, Security, RequestID)
│   ├── providers/       # External integrations (Keycloak)
│   ├── store/           # Persistence layer (PostgreSQL)
│   └── response/        # Standardized API response wrappers
└── themes/              # Custom Keycloak themes
```

## 🛠 Prerequisites

-   **Go**: 1.25+
-   **Docker** & **Docker Compose**
-   **Make** (optional, for convenience)

## 🚦 Quick Start

### 1. Environment Setup

The application is configured via environment variables. For local development, the `Makefile` and `docker-compose.yml` provide sane defaults.

### 2. Launch with Docker

To start the entire stack (PostgreSQL + Keycloak + IAM API):

```bash
make setup
```

This will initialize the database and the Keycloak engine.

### 3. Run Locally (Dev Mode)

If you prefer to run the Go service outside of Docker while keeping the dependencies containerized:

```bash
make up   # Start PG & Keycloak
make run  # Start IAM Core API on :3000
```

## ⚙️ Configuration

Key environment variables:

| Variable | Description | Default |
| :--- | :--- | :--- |
| `PORT` | API Port | `8080` |
| `DATABASE_DSN` | Postgres connection string | `host=localhost ...` |
| `AUTH_URL` | Keycloak Internal URL | `http://localhost:8080` |
| `AUTH_PUBLIC_URL` | Keycloak Public URL (for redirects) | `http://localhost:8080` |
| `AUTH_ADMIN_USER` | Keycloak Admin Username | `admin` |
| `AUTH_ADMIN_PASSWORD`| Keycloak Admin Password | `admin` |
| `AUTH_HUB_REALM` | The main "Hub" realm for brokering | `auth-hub` |

## 🧪 API Endpoints (v1)

### Authentication

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/api/v1/auth/authorize` | Get OIDC Auth URL (sets PKCE cookie) |
| `POST` | `/api/v1/auth/token?method=...` | Exchange credentials/code for token |
| `POST` | `/api/v1/auth/otp/request` | Request a 6-digit OTP code |

*Methods for `/token`: `password`, `oauth`, `otp`*

### Maintenance

-   `GET /health`: Check system status.

---

## 🛡️ Security

-   **BFF Pattern**: The API handles PKCE code verifiers via secure, `HttpOnly`, `SameSite=Lax` cookies to prevent XSS-based code theft.
-   **Security Headers**: Integrated middleware adds `X-Frame-Options`, `X-Content-Type-Options`, and more.
-   **Request Tracing**: Every request is assigned a unique X-Request-ID for better observability.

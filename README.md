# Identity Service

**OAuth2 Authentication & User Management Service**

Part of the SYNERGIE Hub National Étudiant platform.

---

## 🎯 Purpose

The Identity Service provides:
- **Authentication** (OAuth2, local credentials)
- **User Management** (profiles, roles, permissions)
- **Token Management** (JWT generation & validation)
- **Access Control** (RBAC/ABAC)
- **Audit Trails** (immutable logs of all identity changes)

---

## 🏗️ Architecture

### Internal Structure

```
identity-service/
├── main.go              # Entry point
├── config/              # Configuration
├── domain/              # Business entities (User, Token, Role)
├── repository/          # Data access (PostgreSQL)
├── usecase/             # Application logic (authentication, token)
├── handler/             # HTTP & gRPC handlers
│   ├── http/           # REST endpoints
│   └── grpc/           # gRPC services
├── middleware/          # Auth middleware
└── test/               # Tests & fixtures
```

### Technology Stack

- **Language:** Go 1.26
- **Database:** PostgreSQL 18.3
- **Authentication:** JWT (RS256)
- **API:** REST (HTTP) + gRPC

---

## 🚀 Getting Started

### Prerequisites

- Go 1.26+
- PostgreSQL running (via `make dev-up`)
- Docker (for running in containers)

### Development

```bash
# Install dependencies
go mod download

# Run locally
go run main.go

# With environment variables
APP_PORT=8080 LOG_LEVEL=debug go run main.go

# Run tests
go test ./... -v

# Run with coverage
go test ./... -coverprofile=coverage.out
```

### Docker

```bash
# Build image
docker build -t synergie/identity-service:latest .

# Run container
docker run -p 8080:8080 \
  -e DB_HOST=postgres \
  -e DB_USER=synergie \
  -e DB_PASSWORD=synergie_dev_pwd \
  synergie/identity-service:latest
```

---

## 📡 API Endpoints

### REST API

#### Create User

```http
POST /api/v1/users
Content-Type: application/json

{
  "email": "user@example.com",
  "firstName": "John",
  "lastName": "Doe",
  "password": "secure_password_123"
}

HTTP/1.1 201 Created
{
  "id": "user-uuid",
  "email": "user@example.com",
  "firstName": "John",
  "lastName": "Doe",
  "createdAt": "2026-04-07T12:00:00Z"
}
```

#### Get User

```http
GET /api/v1/users/:id
Authorization: Bearer <jwt-token>

HTTP/1.1 200 OK
{
  "id": "user-uuid",
  "email": "user@example.com",
  "firstName": "John",
  "lastName": "Doe",
  "roles": ["student"],
  "createdAt": "2026-04-07T12:00:00Z"
}
```

#### Login

```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "secure_password_123"
}

HTTP/1.1 200 OK
{
  "accessToken": "eyJhbGciOiJIUzI1NiIs...",
  "refreshToken": "eyJhbGciOiJIUzI1NiIs...",
  "expiresIn": 900,
  "tokenType": "Bearer"
}
```

#### Refresh Token

```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refreshToken": "eyJhbGciOiJIUzI1NiIs..."
}

HTTP/1.1 200 OK
{
  "accessToken": "eyJhbGciOiJIUzI1NiIs...",
  "expiresIn": 900,
  "tokenType": "Bearer"
}
```

### gRPC Services

```protobuf
service IdentityService {
  rpc GetUser(GetUserRequest) returns (GetUserResponse);
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
}
```

---

## 🧪 Testing

### Run All Tests

```bash
go test ./... -v
```

### Run Specific Test

```bash
go test ./domain/... -v
go test ./repository/... -v -run TestGetUser
```

### Coverage

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

**Target Coverage:** > 90% for core domain logic

---

## 🔐 Security

### Password Storage

- Uses bcrypt with appropriate cost factor
- Never stored in plain text
- Salt automatically generated per password

### Token Management

- JWT tokens signed with RSA-2256
- Access tokens: 15 minute expiry
- Refresh tokens: 7 day expiry + rotation
- Token validation on every protected endpoint

### Best Practices

- Passwords validated against OWASP guidelines
- Rate limiting on authentication endpoints
- Audit trail for all identity changes
- mTLS for service-to-service communication

---

## 📊 Monitoring

### Health Endpoint

```bash
curl http://localhost:8080/health
```

### Metrics Endpoint

```bash
curl http://localhost:8080/metrics
```

### Logs

```bash
# View logs from docker container
docker logs -f synergie_identity_service

# Check Loki/ELK for centralized logs
# Go to http://localhost:3000 (Grafana)
```

---

## 🔄 Integration Points

- **Database:** PostgreSQL 18.3
- **Cache:** Redis (session storage, token blacklist)
- **Search:** N/A (no search in this service)
- **Events:** Publishes events to Kafka
  - `UserCreated`
  - `UserUpdated`
  - `TokenGenerated`
  - `LoginSuccess`
  - `LoginFailure`

---

## 📚 Related Documentation

- [SYNERGIE Architecture](../../labs/architecture/PLAN_TECHNIQUE_SYNERGIE.md)
- [Database Schema](../../labs/data-model/CANONICAL_DATA_MODEL.md)
- [Development Guide](../../docs/DEVELOPMENT.md)
- [Conventions](../../CONVENTIONS.md)

---

## 🚦 Phase Roadmap

### Phase 1 (Current)

- [x] Service skeleton
- [ ] User creation & management
- [ ] Local authentication (email/password)
- [ ] JWT token generation
- [ ] Basic RBAC
- [ ] Health & metrics endpoints

### Phase 2+

- [ ] OAuth2 providers (Google, Microsoft)
- [ ] Two-factor authentication
- [ ] Session management
- [ ] Audit trail visualization
- [ ] Admin dashboard

---

## 👤 Author

**Service Owner:** Sayouba OUEDRAOGO (@oswiser9)  
**Email:** ataraxie7.0@gmail.com

---

## 📝 Version

- **Service Version:** 0.0.1 (WIP)
- **Last Updated:** 7 avril 2026
- **Status:** 🟡 In Development (Phase 1)

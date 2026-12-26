# Game Backend

A modular Go backend for multiplayer games, with REST APIs for player accounts and matchmaking, MySQL persistence, Redis-backed waiting lists, and gRPC contracts for player presence.

The codebase separates HTTP delivery, application services, and infrastructure adapters. It includes a scheduled matchmaking workflow and Redis Pub/Sub events for matched players.

> **Status:** Active development.

## Capabilities

- **Player accounts:** Phone-number registration, bcrypt password hashing, login, and authenticated profile retrieval.
- **Authentication:** JWT access and refresh token issuance.
- **Authorization:** Permission middleware backed by role and user ACL records in MySQL; user-specific permission merging remains incomplete.
- **Matchmaking:** Category-based Redis sorted sets, scheduled pair selection, and publication of matched-player events.
- **Presence:** Redis presence writes with expiration, plus a gRPC service contract and client adapter. Presence reads are currently a placeholder.
- **Infrastructure:** SQL migrations, environment-based configuration overrides, request IDs, structured HTTP logging, and local dependency services through Docker Compose.

## Technology

| Component | Technology |
| --- | --- |
| Language | Go |
| HTTP API | Echo |
| Persistence | MySQL 8.0, `database/sql` |
| Waiting lists and messaging | Redis 6.2, go-redis |
| Service communication | gRPC, Protocol Buffers |
| Authentication | JWT, bcrypt |
| Configuration | Koanf, YAML, environment variables |
| Scheduling | gocron |
| Logging | Zap, Lumberjack |
| Migrations | sql-migrate |

## Architecture

```mermaid
flowchart LR
    Client[HTTP client] --> HTTP[Echo handlers and middleware]
    HTTP --> Services[Application services]
    Services --> MySQL[(MySQL)]
    Services --> Redis[(Redis)]
    Scheduler[Matchmaking scheduler] --> Matching[Matching service]
    Matching --> Redis
    Matching --> PresenceClient[gRPC presence client]
    PresenceClient --> PresenceServer[Presence service]
    PresenceServer --> Redis
```

The diagram shows the intended connections between components. The presence path requires the fixes listed below before matchmaking works end to end.

```text
adapter/        External service clients and Redis event publisher
cmd/            Separate HTTP, presence, scheduler, and example entry points
config/         Configuration types, defaults, and loading
contract/       Broker interfaces, protobuf definitions, and generated Go code
delivery/       HTTP handlers, middleware, and gRPC server
entity/         Domain types, roles, permissions, and events
logger/         Structured logging configuration
param/          Application request and response types
pkg/            Shared error, password, timestamp, and mapping utilities
repository/     MySQL and Redis access, migrations, and migration runner
scheduler/      Recurring matchmaking jobs
service/        Application logic and dependency interfaces
validator/      Request validation
main.go         Combined HTTP API and matchmaking scheduler
```

## Local setup

### Requirements

- A Go toolchain compatible with the `go 1.27.3` directive in [go.mod](go.mod).
- Docker with Docker Compose.
- Git.

Run all application commands from the repository root so configuration and migration paths resolve correctly.

### 1. Clone and install dependencies

```sh
git clone https://github.com/esmaeil-taheri/Game-Backend.git
cd Game-Backend
go mod download
```

### 2. Start MySQL and Redis

```sh
docker compose up -d
docker compose ps
```

Wait for MySQL to become healthy before starting the API. The supplied [config.yml](config.yml) matches the local Compose services.

| Service | Local address |
| --- | --- |
| HTTP API | `http://localhost:8088` |
| MySQL | `localhost:3308` |
| Redis | `localhost:6380` |
| Presence gRPC server | `localhost:8086` |

### 3. Start the API

For account and queue-enrollment API development:

```sh
go run ./cmd/httpserver
```

The HTTP entry point applies pending MySQL migrations on startup. It does not start the matchmaking scheduler.

Verify that the HTTP process responds:

```sh
curl http://localhost:8088/health-check
```

The health endpoint reports HTTP process availability; it does not check MySQL, Redis, or the presence service.

### Optional processes

| Command | Runs |
| --- | --- |
| `go run .` | HTTP API and matchmaking scheduler, plus a profiling listener on port `8099` |
| `go run ./cmd/presenceserver` | Presence gRPC server on port `8086` |
| `go run ./cmd/scheduler` | Standalone matchmaking scheduler |

Use the combined entry point **or** the separate HTTP and scheduler entry points. Running both schedulers against the same queues can produce duplicate matches. The scheduler requires the presence service, whose current implementation is incomplete.

Stop the dependency containers with:

```sh
docker compose stop
```

## Configuration

Configuration loads in this order, with later sources overriding earlier values:

1. Defaults in `config/default.go`.
2. The root `config.yml` file.
3. Environment variables prefixed with `game_backend_`.

Single underscores represent nested keys; double underscores preserve underscores within a key name. For example, `game_backend_AUTH_SIGN__KEY` overrides `auth.sign_key`.

PowerShell example:

```powershell
$env:game_backend_AUTH_SIGN__KEY = "replace-with-a-random-development-secret"
go run ./cmd/httpserver
```

| Setting | Default or supplied value | Purpose |
| --- | --- | --- |
| `http_server.port` | `8088` | HTTP listener port |
| `auth.access_expiration_time` | `24h` | Access token lifetime |
| `auth.refresh_expiration_time` | `168h` | Refresh token lifetime |
| `matching_service.waiting_timeout` | `2m` | Timeout returned when a player joins a queue |
| `scheduler.match_waited_users_interval_in_seconds` | `30` | Matchmaking interval |
| `presence_service.expiration_time` | `60m` | Redis presence-key lifetime |
| `application.graceful_shutdown_timeout` | `5s` | Shutdown timeout |

The queue timeout returned by the API is currently separate from the matching worker's hardcoded five-minute eligibility window and one-minute presence check.

The supplied credentials and Compose settings are for local development. Current entry points log the loaded configuration, including secret fields, and the combined entry point exposes a profiling listener on all interfaces. Redact configuration logs and restrict profiling before using sensitive credentials or deploying the application.

## HTTP API

Protected routes expect `Authorization: Bearer <access_token>`.

| Method | Route | Access | Purpose |
| --- | --- | --- | --- |
| `GET` | `/health-check` | Public | HTTP liveness response |
| `POST` | `/users/register` | Public | Register a player |
| `POST` | `/users/login` | Public | Return player information and tokens |
| `GET` | `/users/profile` | Authenticated | Retrieve the current player's profile and update presence |
| `POST` | `/matching/add-to-waiting-list` | Authenticated | Update presence and enqueue the current player |
| `GET` | `/backoffice/users/` | Requires `user-list` permission | Currently returns placeholder user data |

### Register

```http
POST /users/register
Content-Type: application/json

{
  "name": "Player One",
  "phone_number": "09123456789",
  "password": "ExamplePass123!"
}
```

Phone numbers must match `09` followed by nine digits. Names must contain 3–50 characters. Passwords must contain at least eight characters using letters, digits, or `!@#$%^&*`; bcrypt also imposes a 72-byte input limit. Phone-number verification is not implemented.

### Log in

```http
POST /users/login
Content-Type: application/json

{
  "phone_number": "09123456789",
  "password": "ExamplePass123!"
}
```

The response contains `user` and `tokens`, with `access_token` and `refresh_token` fields. A token refresh endpoint is not yet implemented.

### Join a matchmaking queue

```http
POST /matching/add-to-waiting-list
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "category": "football"
}
```

The server obtains the player ID from the authenticated claims. Currently, request validation accepts only `football`, although the worker also enumerates `history`.

With the supplied configuration, the response is:

```json
{
  "timeout_in_nanoseconds": 120000000000
}
```

This response confirms queue enrollment. Match results are published through Redis Pub/Sub; this route does not return a game session.

## Current limitations

- Presence retrieval returns generated timestamps instead of reading Redis. The gRPC server also registers an empty server instance rather than its configured instance.
- Backoffice user listing returns placeholder data, and user-specific ACL records are not merged into effective permissions.
- Protected routes do not yet enforce the distinction between access and refresh token subjects.
- Match selection, event publication, and queue removal are independent operations. Atomic claiming, idempotency, retries, and durable event delivery remain to be implemented.
- Redis Pub/Sub does not retain events for disconnected subscribers. The supplied Redis configuration also disables persistence.
- The repository includes domain types for games and questions, but does not yet expose a complete gameplay API.
- Automated tests and a CI workflow have not yet been added.

## Development checks

```sh
go build ./...
go vet ./...
go test ./...
```

These are verification commands, not a claim that the current checkout passes them. There are currently no automated test files; integration coverage for account flows, permissions, presence, and matchmaking is a priority.

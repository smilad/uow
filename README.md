# uow — Cloud-Native DDD Service

Go service showcasing Clean Architecture + Domain-Driven Design with User & Order bounded contexts.

## Architecture

```
cmd/api          → composition root: wires all deps, starts HTTP server
internal/
  domain/        → innermost layer — zero external deps
    entity/      → User & Order aggregates
    valueobject/ → Email, Money
    event/       → UserCreated, OrderPlaced domain events
    repository/  → port interfaces (not implementations)
    service/     → OrderDomainService
  usecase/       → application business rules (CQRS split)
    command/     → CreateUser, PlaceOrder
    query/       → GetUser, GetOrder
    port/        → inbound use-case interfaces
    dto/         → use-case-level input/output structs
  adapters/      → outbound implementations of domain ports
    repository/postgres/ → in-memory repos (swap for real DB)
  delivery/      → inbound adapters
    http/        → handlers, router, middleware, request/response DTOs
  model/         → persistence models (db tags) — distinct from entities
  config/        → config struct + loader
pkg/             → shared utilities (logger, errors)
```

## Dependency Rule

```
delivery / adapters  →  usecase  →  domain
```

Domain imports nothing from outside itself. Usecase imports domain only.

## Run

```bash
make run
```

## API

| Method | Path          | Description    |
|--------|---------------|----------------|
| POST   | /users        | Create a user  |
| GET    | /users/{id}   | Get a user     |
| POST   | /orders       | Place an order |
| GET    | /orders/{id}  | Get an order   |

### Create user

```bash
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"id":"u1","name":"Alice","email":"alice@example.com"}'
```

### Place order

```bash
curl -X POST http://localhost:8080/orders \
  -H 'Content-Type: application/json' \
  -d '{
    "id":"o1","user_id":"u1",
    "items":[{"product_id":"p1","name":"Widget","quantity":2,"price":500,"currency":"USD"}]
  }'
```

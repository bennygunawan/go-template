# go-template
template go

baseapp/
├── go.mod
├── go.sum
├── README.md
├── CHANGELOG.md
│
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/                     # app-specific wiring (NOT reusable)
│   ├── app/
│   │   ├── container.go          # dependency wiring
│   │   └── server.go             # http server bootstrap
│   │
│   ├── delivery/
│   │   └── http/
│   │       ├── router.go
│   │       ├── middleware.go
│   │       └── user_handler.go
│   │
│   └── config/
│       └── config.go
│
├── user/                         # reusable feature module
│   ├── model.go
│   ├── repository.go             # interface only
│   ├── service.go
│   ├── errors.go
│   └── service_test.go
│
├── order/
│   ├── model.go
│   ├── repository.go
│   ├── service.go
│   ├── errors.go
│   └── service_test.go
│
├── domain/                       # shared primitives
│   ├── pagination.go
│   ├── entity.go
│   └── event.go
│
├── platform/                     # infrastructure abstraction
│   ├── database/
│   │   ├── db.go
│   │   ├── tx.go
│   │   └── migration.go
│   │
│   ├── redis/
│   │   └── client.go
│   │
│   └── clock/
│       └── clock.go
│
├── adapters/                     # infra implementations
│   └── gorm/
│       ├── user_repository.go
│       └── order_repository.go
│
├── pkg/                          # pure utilities
│   ├── logger/
│   ├── errors/
│   ├── response/
│   ├── validator/
│   └── id/
│
├── testutil/
│   └── mock.go
│
└── docs/
    └── architecture.md

# todo
import (
    "github.com/golang-migrate/migrate/v4"
    _ "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
    m, _ := migrate.New(
        "file://db/migrations",
        "postgres://localhost:5432/db?sslmode=disable",
    )
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        log.Fatal(err)
    }
}

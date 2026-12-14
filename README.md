# Go Modular Monolith Base Architecture (`github.com/Lucifer07/modular`)

Generic, domain-agnostic **Modular Monolith** starter template menggunakan Go, Uber `fx`, Fiber, dan Event-Driven in-process communication — siap dipakai untuk project apa pun dan siap di-extract menjadi microservice jika dibutuhkan.

## Struktur Arsitektur

```text
.
├── cmd/server/main.go               # Single binary entrypoint (Cobra)
├── environments/                    # Unified config (.env + config.yml)
├── migrations/                      # Schema-per-module SQL migrations
│   ├── user/
│   └── notification/
├── internal/
│   ├── app/app.go                   # Single fx.App composition root
│   ├── platform/                    # Shared infra (Config, Logger, EventBus, DB, Cache, HTTP/gRPC)
│   │   └── 0module.go
│   ├── gateway/                     # In-process HTTP route composition
│   │   └── 0module.go
│   └── modules/                     # Domain modules (vertical slices)
│       ├── user/                    # Contoh producer module
│       │   ├── 0module.go           # Pure fx.Module wiring
│       │   ├── contract.go          # Public interface & DTO
│       │   ├── adapter.go           # In-process Contract adapter
│       │   └── internal/            # Compiler-enforced private boundary
│       │       ├── entity/
│       │       ├── repository/      # + 0module.go (fx.Private)
│       │       ├── service/         # + 0module.go (fx.Private)
│       │       └── handler/         # + 0module.go (fx.Private + http_routes)
│       └── notification/            # Contoh event-driven consumer module
│           ├── 0module.go
│           ├── contract.go
│           ├── adapter.go
│           └── internal/
│               ├── service/         # + 0module.go
│               ├── handler/         # + 0module.go
│               └── subscriber/      # + 0module.go (EventBus listener)
├── pkg/
│   ├── errors/                      # Shared error definitions
│   └── events/                      # Shared integration event contracts
└── tests/
    └── architecture_test.go         # End-to-end in-process cross-module test
```

## Prinsip Utama

1. **Single Runtime & Shared Infrastructure (`internal/app` + `internal/platform`)**
   - Satu `fx.New(...)`, satu connection pool DB/Redis, satu lifecycle graceful shutdown.
2. **Boundary Keras di Level Compiler & DI**
   - Semua detail implementasi modul berada di `internal/modules/<nama>/internal/...` sehingga Go compiler melarang modul lain meng-import-nya.
   - Setiap layer memiliki `0module.go` dengan `fx.Private`; root `0module.go` hanya merakit layer dan mengekspor `Contract` (implementasi dipisah di `adapter.go`).
3. **Komunikasi Antar-Modul**
   - **Sync**: Panggil `Contract` interface modul lain secara in-process (tanpa network hop).
   - **Async / Decoupled**: Publish & subscribe integration event lewat `platform/eventbus` + `pkg/events` untuk memutus circular dependency.
4. **Siap Di-extract Menjadi Microservice**
   - Karena modul lain hanya bergantung pada `Contract` dan `eventbus.Bus`, untuk melepas 1 modul ke service terpisah cukup:
     1. Ganti `adapter.go` (in-process) dengan gRPC/HTTP client adapter untuk `Contract` tersebut.
     2. Ganti implementasi `eventbus.Bus` di `internal/platform` dari in-memory ke message broker (NATS / RabbitMQ / Redis Streams / Kafka).
     3. Buat `cmd/<module>/main.go` baru dengan `platform.Module()` + `<module>.Module()`.
5. **Isolasi Data & Linter Guardrails**
   - Tiap modul memiliki folder migrasi & schema DB sendiri (`migrations/<module>/`).
   - `.golangci.yaml` (`depguard`) menjaga `platform` tetap bebas dari import domain dan menjaga aturan dependensi antar modul.

## Menambah Modul Baru

1. Duplikasi struktur `internal/modules/user/` menjadi `internal/modules/<nama_modul>/`.
2. Definisikan interface publik & DTO di `contract.go` dan implementasi adapter di `adapter.go`.
3. Daftarkan `<nama_modul>.Module()` di `internal/app/app.go`.
4. Tambahkan folder migrasi `migrations/<nama_modul>/`.

## Menjalankan & Menguji

```bash
make test    # Jalankan unit & integration test (-race)
make lint    # Jalankan golangci-lint (termasuk depguard)
make build   # Build single binary ke ./bin/modular
make run     # Jalankan server lokal
```

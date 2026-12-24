# taskctl

`taskctl` reads `id,priority` CSV records, sorts tasks by priority, and prints the highest-priority records as JSON.

## Environment

Run commands in WSL2 from this `D14_deliverable_repo` directory. The parent `程序示例_Kimi` directory supplies `go.mod`. Go 1.26+ and `golangci-lint` are required.

## Run

```bash
go run ./cmd/taskctl -file tasks.csv -limit 2
make build
```

## Test and lint

```bash
make test
make lint
```

## Design choices

- `cmd/taskctl` only parses flags and handles process I/O.
- `internal/store` owns CSV decoding and validation.
- `internal/report` owns sorting and limiting; its dependency direction is one-way.
- In-memory data avoids database setup while keeping package boundaries explicit.

# Race detector exercise

## Green test run

Run in WSL2 from the module root:

```bash
go test -race ./D21_race_retrospective
```

All tests exercise `Counter`, which protects its field with `sync.Mutex`.

## Intentional race (expected to fail)

Build and run the demonstration separately from tests:

```bash
go run -race ./D21_race_retrospective -demo-race
```

## How to read the report

1. `WARNING: DATA RACE` identifies the report type.
2. The first goroutine stack (`Previous write` or `Read`) names the source file, line, and read/write operation.
3. The second stack (`Concurrent write` or `Read`) names the other conflicting access. The pair must be one write and at least one other read/write of the same memory address.
4. `Goroutine ... created at` shows where each goroutine was started, which helps trace its ownership and lifecycle.
5. After the stacks, the summary reports `Found 1 data race(s)` and the process exits non-zero.

# Task API

The service exposes three endpoints. Error responses use `{"error":"..."}`.

## Endpoints

| Method | Path | Success | Description |
| --- | --- | --- | --- |
| GET | `/healthz` | 200 | Health check |
| POST | `/tasks` | 201 | Create a task from `{"title":"..."}` |
| GET | `/tasks/{id}` | 200 | Read a task by ID |

## Error codes

| Status | Meaning |
| --- | --- |
| 400 | Invalid JSON, unknown JSON field, trailing JSON, or empty title |
| 404 | Task ID does not exist |
| 405 | HTTP method is not allowed for the path |
| 413 | Request body exceeds 1024 bytes |
| 504 | Handler deadline exceeded |

## Example

Run from the module root in WSL2:

```bash
go run ./D18_http_testing
```

Then call:

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"write API tests"}'
```

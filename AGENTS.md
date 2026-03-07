# Agent Instructions

## Language & Style
- All code is Go. Use idiomatic Go conventions.
- Use `t.Errorf` / `t.Fatalf` for test assertions (no third-party test frameworks).
- Write table-driven tests where appropriate.
- Every exported function must have a doc comment.

## Project Structure
- `pkg/strutil/` — string utility functions
- `pkg/mathutil/` — numeric utility functions
- `cmd/demo/` — example CLI that uses the packages
- Tests live next to the code they test (`_test.go` suffix).

## Testing
- Run tests with: `go test ./... -race`
- All new functions must have corresponding tests.
- Aim for edge case coverage (empty inputs, zero values, negative numbers).

## CI
- CI runs `go build ./...`, `go test ./... -v -race`, and `go vet ./...`
- All checks must pass before merge.

# ai-devenv

A small Go utility library used as a test bed for [Hummingbird](https://github.com/redhat/hummingbird), an unattended AI coding agent.

## Packages

- **`pkg/strutil`** — String utilities: `Reverse`, `IsPalindrome`, `WordCount`, `Truncate`, `CamelToSnake`
- **`pkg/mathutil`** — Numeric utilities: `Clamp`, `Abs`, `Max`, `Min`, `Sum`, `Mean`, `IsPrime`, `Fibonacci`, `RoundTo`

## Usage

```go
import "github.com/p5/ai-devenv/pkg/strutil"

strutil.Reverse("hello")        // "olleh"
strutil.IsPalindrome("racecar") // true
```

## Development

```bash
go test ./... -race    # run tests
go vet ./...           # lint
go run ./cmd/demo      # run demo
```

## License

Apache 2.0

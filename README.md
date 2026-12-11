# lint

Custom `go/analysis` static analyzers for `dowhaus` Go repositories.

## Included Analyzers

- `nosetmap`: Disallows naked `map[K]struct{}` and `map[K]bool` set maps outside `github.com/dowhaus/sets` (`//nolint:nosetmap` overrides when needed).
- `noinit`: Disallows `func init()` functions (`//nolint:noinit` overrides).
- `nologpkg`: Disallows importing the stdlib `"log"` package in favor of `"log/slog"` (`//nolint:nologpkg` overrides).
- `noblankerr`: Disallows discarding error values via blank assignment such as `_ = err` outside `_test.go` and generated files (`//nolint:noblankerr` overrides).

## Usage

```sh
go run github.com/dowhaus/lint/cmd/dowhaus-lint@latest ./...
```

## License

BSD 2-Clause. See [LICENSE](LICENSE).

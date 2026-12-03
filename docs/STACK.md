# Stack

## Used

| Tool | Why |
|---|---|
| Go >= 1.23 | Build, test and format with one toolchain. |
| Go modules | Module definition with checksum file `go.sum`. |
| gofmt and go vet | Formatting and static checks. |
| go test | Unit tests, runnable examples and coverage. |
| awk and POSIX sh | Lite skill scripts that run without the CLI. |

The module has no third-party dependencies.

## Discarded

| Tool | Why not |
|---|---|
| testify | The standard testing package is sufficient. |
| Makefile or shell gates | Not portable to Windows; the gate is a Go program. |

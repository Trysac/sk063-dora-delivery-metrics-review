# Architecture

## Purpose

`github.com/Trysac/sk063-dora-delivery-metrics-review` is a small Go module that uses only the standard library. It computes DORA metrics (lead time, deploy frequency, change failure rate, recovery time) from a CSV file, assigns performance bands, evaluates rules SK063-R01 to SK063-R07 and proposes actions. The user exports the CSV; the tool never queries git, CI or incident systems.

## Shape

```text
cmd/dorareview  (thin entry point: flags, file reading, exit codes)
        |
        v
package doradeliverymetricsreview (repository root)
        +-- CSV parsing, metric computation, banding, rule evaluation
        +-- deterministic output in json or md
```

- **Root package**: holds the compute, trend and rules logic and the output formats. It is the public API.
- **cmd/dorareview**: maps the root package results to the commands `compute`, `trend` and `rules` and to exit codes 0, 1 and 2.
- **skill/**: an independent awk and sh implementation of the lead-time check, with no dependency on the CLI.

## Behaviour

- Output is intended to be byte-identical across runs on the same input, with a stable finding order.
- No network access, no environment reads, no execution of analysed data, no global mutable state.
- Invalid input is reported as an error; the CLI converts usage and CSV errors to exit code 2.

## Status

The code was not compiled or run while this documentation was written. Build, vet and test results are unverified.

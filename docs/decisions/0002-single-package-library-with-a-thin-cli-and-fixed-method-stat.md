# Single-package library with a thin CLI and fixed-method statistics

Status: accepted (generated, pending human review)

## Context

The skill needs a deterministic offline CLI that turns a deploys CSV into the four DORA metrics, bands and rule findings, and the quality gates measure coverage on the root package only.

## Decision

All logic (parsing, analysis, rendering, argument handling via Run) lives in the root package using only the standard library; cmd/dorareview only calls Run. Statistics use a fixed method: median as the mean of the two middle values and the nearest-rank 85th percentile. No clock is read: windows are relative to the newest deploy and the trend uses the last three 30-day windows.

## Consequences

The CLI is fully unit-testable and byte-identical across runs. Thresholds are fixed constants, and the timestamp parsing is limited to a few layouts. The awk lite scripts duplicate a subset of the logic and treat timestamps as UTC.

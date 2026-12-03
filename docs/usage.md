# Usage

## Commands

- `dorareview compute <csv> [--window 90d] [--format json|md]` computes metrics, bands, trend, findings and actions.
- `dorareview trend <csv> [--window 90d] [--format json|md]` prints the last three 30-day windows and rule SK063-R07.
- `dorareview rules [--format json|md]` lists the rules.

## Input

Columns `commit_at`, `deploy_at`, `failed`, `restored_at` (any order, case-insensitive). Timestamps are RFC 3339, `YYYY-MM-DDTHH:MM:SS`, `YYYY-MM-DD HH:MM:SS` or `YYYY-MM-DD`. `failed` accepts true/false, yes/no, y/n, 1/0 or empty. `restored_at` may be empty. Limits: 10 MiB, 100000 rows.

## Method

- Lead time: `deploy_at - commit_at`, median (mean of the two middle values for an even count) and nearest-rank 85th percentile.
- Deploy frequency: deploys per week over the `--window` length, or over the observed span (at least one day) when no window is given.
- Change failure rate: failed deploys divided by deploys.
- Recovery time: `restored_at - deploy_at` of failed deploys, median and p85.
- `--window 90d` keeps deploys in the 90 days before the newest deploy. No clock is read.

## Flags

`--window Nd` (1 to 3650 days) and `--format json|md` (default json), as `--flag value` or `--flag=value`.

## Exit codes

0 no findings, 1 findings, 2 usage error or invalid CSV.

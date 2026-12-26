# dora-delivery-metrics-review

Teams have delivery data in git and CI, but no diagnosis of it. This Go CLI reads a CSV of deployments and changes that you export yourself, computes the four DORA metrics (lead time, deploy frequency, change failure rate, recovery time), places each metric in a performance band, and reports rule findings. It runs offline and deterministically: it makes no network calls, reads no environment variables, and never executes the analysed data. It describes teams, never individuals.

## Install

```sh
go install github.com/Trysac/sk063-dora-delivery-metrics-review/cmd/dorareview@latest
```

Requires Go 1.23 or later. The agent skill lives in `skill/dora-delivery-metrics-review/` and runs without building the CLI: its POSIX awk script reads the same CSV and prints findings.

## Use it in an agent

The skill is the folder `skill/dora-delivery-metrics-review/`. Copy it to where your agent looks for skills; for Claude Code:

```sh
git clone --depth 1 https://github.com/Trysac/sk063-dora-delivery-metrics-review.git
mkdir -p ~/.claude/skills
cp -r sk063-dora-delivery-metrics-review/skill/dora-delivery-metrics-review ~/.claude/skills/
```

Start a new session and ask for the task ("Compute our DORA metrics from deploys.csv.") or call it by name: `/dora-delivery-metrics-review`.

## Usage

Input CSV columns: `commit_at`, `deploy_at`, `failed`, `restored_at`.

```sh
dorareview compute deploys.csv [--window 90d] [--format json|md]
dorareview trend deploys.csv
dorareview rules
```

- `compute` prints the metrics, the overall band and the findings. `--format` selects `json` (default output fields: `metrics`, `band`, `trend`, `findings`) or `md`.
- `trend` reports the trend across windows and outliers.
- `rules` lists the rule identifiers and their thresholds.

Example (the run result is not recorded here; this is the command shape):

```sh
dorareview compute testdata/known.csv --format md
echo "exit code: $?"
```

Rules:

- SK063-R01: lead time above the threshold (fixed at 168 hours).
- SK063-R02: deploy frequency of one per week or less.
- SK063-R03: change failure rate above 15 %.
- SK063-R04: recovery time longer than one day.
- SK063-R05: fewer than 20 deployments in the sample; every metric is then unreliable.
- SK063-R06: inconsistent dates, such as a deployment earlier than its commit.
- SK063-R07: trend worsening across two windows (CLI `trend` command only).

Median and 85th percentile use a fixed method. Limits: the lead-time threshold is not configurable, the awk script treats timestamps as UTC, ignores time-zone offsets and splits fields on commas only.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | No findings |
| 1 | One or more findings |
| 2 | Usage error or invalid CSV |

Security model and limits: see [docs/SECURITY.md](docs/SECURITY.md).

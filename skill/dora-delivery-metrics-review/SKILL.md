---
name: dora-delivery-metrics-review
description: "Compute DORA metrics (lead time, deploy frequency, change failure rate, recovery time) from provided CSV files, interpret the bands and propose actions. Offline; the user exports the data. Use when measuring DORA metrics or explaining a change in delivery performance."
metadata:
  version: "1.0.0"
---

# DORA delivery metrics review (lite)

## When to use

The user asks for DORA metrics, the lead time of changes, why the failure rate rises, or a delivery improvement plan, or provides `deploys.csv` or `changes.csv`.

## When NOT to use

- Pulling data from GitHub, GitLab or an incident tool: the skill is offline; export CSV files first.
- Individual performance evaluation: DORA metrics describe a delivery system, not people.
- Speeding up a slow pipeline: use gitlab-azure-pipelines-optimizer.
- Defining service SLOs: use sre-runbooks-slo.
- Rollout and rollback plans: use deploy-plan-rollback.

## Flow

1. Ask for a CSV with the columns `commit_at`, `deploy_at`, `failed`, `restored_at`.
2. Run `sh scripts/leadtime.sh deploys.csv`.
3. Read the lead time median and any findings, using `references/dora-definitions.md` for the bands.
4. Relate findings to likely causes; propose three prioritised actions.
5. State the data limits: small samples, one team, no individual comparison.

## Scripts

`scripts/leadtime.sh <csv>` prints findings as `file:line: RULE message` for SK063-R01 (lead time above 168 hours), SK063-R05 (fewer than 20 deploys) and SK063-R06 (inconsistent dates). Exit 0 without findings, 1 with findings, 2 on a usage error. Timestamps are read as UTC and the CSV must not quote commas.

Analyse the user's own exported data only; never compare people, only teams.

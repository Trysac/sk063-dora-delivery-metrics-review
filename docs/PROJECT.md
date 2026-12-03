# Project record

## Objective

Engineering managers have delivery data in git and CI but no diagnosis of it. The tool reads a CSV of deployments and changes, computes the four DORA metrics, interprets the bands and proposes up to three prioritised actions, without buying a metrics platform. Results describe teams only.

## Scope

- In scope: the CLI commands `compute`, `trend` and `rules` with `--format json|md`, the CSV input with columns `commit_at`, `deploy_at`, `failed`, `restored_at`, rules SK063-R01 to SK063-R07, exit codes 0, 1 and 2, and the lite agent skill with its awk script.
- Out of scope: extracting data from GitHub, CI or incident tools; evaluating individual performance; any network access.

## Distribution

Public open-source under the MIT license. The lite skill is free. A paid PRO pack is planned at USD 9; it is not part of the public repository.

## Timeline

| Date | Event |
|---|---|
| 2026 | Repository created from the factory utility template. |

## Effort metrics

Measured values only; a value that has not been measured stays "pending measurement".

| Metric | Value |
|---|---|
| Tokens (input / output) | 564753 / 95970 |
| Hours (human) | pending measurement |
| Cost (USD) | 1.1421 |

## Factory run sk063 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4681 | 72873 | 5250 | 0 | 0.3795 |
| 2026-12-03 | fix-1 | claude-sonnet-5-5 | no | 14 | 2099 | 21335 | 114836 | 0.1648 |
| 2026-12-03 | audit | claude-sonnet-5-5 | no | 10 | 5365 | 48237 | 109200 | 0.1852 |
| 2026-12-03 | fix-2 | claude-sonnet-5-5 | no | 22 | 9751 | 32190 | 326757 | 0.4087 |
| 2026-12-03 | docs | claude-haiku-5-5 | no | 9233 | 5882 | 0 | 0 | 0.0039 |

Total: $1.1421. Prices: Anthropic list prices. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).

# Rules

All rules are heuristics over the exported data. They describe a team's delivery system and never evaluate individuals.

## SK063-R01

What: median lead time is above 168 hours. Why: long waits hide risk and slow feedback. Fix: smaller pull requests, faster reviews and pipelines. Caveat: the threshold is fixed; commit dates can be rewritten by rebases.

## SK063-R02

What: one deploy per week or fewer. Why: infrequent releases batch risk. Fix: release smaller changes more often. Caveat: frequency uses the window or observed span.

## SK063-R03

What: more than 15 percent of deploys are marked failed. Why: unstable changes. Fix: tests on failing paths, smaller batches, rollback drills. Caveat: depends on how the team marks failures.

## SK063-R04

What: median recovery above 24 hours. Why: long outages. Fix: alerting, rollback, runbooks. Caveat: only failed rows with a restored_at count.

## SK063-R05

What: fewer than 20 deploys. Why: medians over small samples are noisy. Fix: widen the window or gather more data. Caveat: always reported for small samples.

## SK063-R06

What: deploy_at before commit_at, or restored_at before deploy_at. Why: the data is wrong. Fix: correct the export. Caveat: such rows are excluded from lead time or recovery; at most 100 rows are listed.

## SK063-R07

What: lead time or change failure rate strictly worse in each of the last three 30-day windows. Why: a degrading delivery system. Fix: look for what changed. Caveat: needs deploys in all three windows.

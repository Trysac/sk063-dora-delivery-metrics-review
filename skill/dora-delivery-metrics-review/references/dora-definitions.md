# DORA definitions and bands

| Metric | Definition | Elite | High | Medium | Low |
|---|---|---|---|---|---|
| Lead time | deploy_at minus commit_at, median | under 24 h | up to 7 days | up to 30 days | longer |
| Deploy frequency | deploys per week | daily or more | weekly | monthly | rarer |
| Change failure rate | failed deploys / deploys | up to 5 % | up to 10 % | up to 15 % | above 15 % |
| Recovery time | restored_at minus deploy_at of failed deploys | under 1 h | under 24 h | up to 7 days | longer |

Checklist:

- At least 20 deploys before trusting a median.
- Dates consistent (deploy after commit, restore after deploy).
- Report teams, never individuals.

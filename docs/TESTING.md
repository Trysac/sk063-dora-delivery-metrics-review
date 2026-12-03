# Testing

## Running

```sh
go test -cover .          # tests with coverage summary
go run ./scripts/check    # local gate program
```

## Test layout

- Unit tests and end-to-end tests live in the repository; fixtures are in `testdata/`, including `testdata/known.csv`.
- Every rule (SK063-R01 to SK063-R07) must have at least one positive fixture case and one negative fixture case.
- Exact test file names are not listed here because the source was not reviewed while writing this page; check the repository tree.

## Policy

- Tests exercise the public API and assert return values, returned errors and their messages.
- Output determinism is tested by running the same input twice and comparing bytes.
- Each bug fix starts with a failing test.
- Tests use no network and no wall clock.

## Status

No test run has been recorded for this revision.

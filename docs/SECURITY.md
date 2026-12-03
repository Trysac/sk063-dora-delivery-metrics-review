# Security notes

## Threat model

`github.com/Trysac/sk063-dora-delivery-metrics-review` is a library and CLI without network access, without environment reads and without execution of the analysed data.

Defended:

- **Untrusted input**: the CSV is parsed as data. Malformed rows and invalid timestamps produce errors and exit code 2; the code is intended not to panic on input.
- **Code execution from data**: the CSV content is never executed, evaluated or passed to a shell.
- **Network exposure**: the tool performs no network calls.

Not defended or limited:

- **Dependencies**: the module uses the standard library only, but no scanner has been run on this code yet.
- **Awk script**: it splits fields on commas only and treats timestamps as UTC, so quoted fields with commas and time-zone offsets are not handled correctly. Wrong input can produce wrong metrics.
- **Output trust**: the reports are advisory. Metrics from a sample under 20 deployments are unreliable (rule SK063-R05).
- **Personal data**: CSV columns should not contain personal identifiers; the tool does not redact them.

## Reporting

To report a vulnerability, open a private report with the repository owner instead of a public issue.

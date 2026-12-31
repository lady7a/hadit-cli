# hadit-cli

hadit reads a file of URLs, fetches each one, and scores the response headers
against a fixed rule set. Any URL under the threshold makes the process exit
non-zero, which is enough to fail a pipeline step.

## Quick start

```
go build -o hadit .
printf 'https://a.test\nhttps://b.test\n' > urls.txt
./hadit urls.txt --min-score 3
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--min-score` | `3` | lowest passing score per URL |
| `--timeout` | `10s` | per request timeout |
| `--json` | `false` | emit the report as JSON |

The only positional argument is the URL list. Blank lines and lines starting
with `#` are skipped, so comments can live in the file.

## Rules

| Header | Weight | Accepted value |
| --- | --- | --- |
| Strict-Transport-Security | 3 | contains `max-age=` |
| Content-Security-Policy | 3 | non-empty, no `unsafe-inline` |
| X-Content-Type-Options | 2 | `nosniff` |
| X-Frame-Options | 2 | `DENY` or `SAMEORIGIN` |
| Referrer-Policy | 1 | any non-empty value |
| Permissions-Policy | 1 | any non-empty value |
| Cross-Origin-Opener-Policy | 1 | `same-origin` |

The maximum score is the sum of the weights, 13. A missing header and a header
with a rejected value both count as zero for that rule.

## Sample output

```
$ ./hadit urls.txt --min-score 5
https://a.test	9/13	ok
  missing Content-Security-Policy
  missing Permissions-Policy
https://b.test	2/13	low
  missing Strict-Transport-Security
  missing X-Content-Type-Options
2 checked, 1 below min-score 5
```

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | every URL reached the threshold |
| 1 | at least one URL scored low or failed to load |
| 2 | bad arguments or an unreadable list |

A transport error is reported on its own line and always counts as failing,
regardless of `--min-score`.

## Tests

```
go vet ./...
go test ./...
```

The tests spin up `httptest` servers, so no outbound traffic is needed.

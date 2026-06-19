# migrationsafe

PostgreSQL migration safety checker for backend teams.

`migrationsafe` scans SQL migration files before review or deployment and flags
patterns that commonly cause production incidents: destructive DDL, accidental
full-table rewrites, blocking indexes, unsafe foreign keys, and transaction
mistakes around `CREATE INDEX CONCURRENTLY`.

It is a portfolio project about database change safety. The goal is not to be a
full SQL parser; it is a pragmatic pre-review tool that catches risky migration
shapes early and returns deterministic text or JSON output for CI.

## What it detects

| Rule | Severity | Meaning |
| --- | --- | --- |
| `PG001` | error | `DROP TABLE` is destructive |
| `PG002` | error | `DROP COLUMN` can permanently remove data |
| `PG003` | error | `TRUNCATE` removes all rows and takes strong locks |
| `PG004` | error | `UPDATE` or `DELETE` without `WHERE` |
| `PG005` | error | `CREATE INDEX CONCURRENTLY` inside `BEGIN`/`COMMIT` |
| `PG101` | warn | `CREATE INDEX` without `CONCURRENTLY` |
| `PG102` | warn | adding a `NOT NULL` column in one step |
| `PG103` | warn | adding a foreign key without `NOT VALID` |
| `PG104` | warn | `SET NOT NULL` may scan and lock a table |
| `PG105` | warn | explicit `LOCK TABLE` in a migration |

The scanner ignores semicolons and risky words inside comments, string
literals, quoted identifiers, and dollar-quoted PostgreSQL function bodies.

## Quick start

```bash
go test ./...
go run ./cmd/migrationsafe -path samples/safe
go run ./cmd/migrationsafe -path samples/risky
```

Safe sample:

```text
files=1 statements=3 errors=0 warnings=0
```

Risky sample:

```text
files=1 statements=8 errors=4 warnings=2
samples/risky/001_risky_checkout_changes.sql:3 [error] PG005 CREATE INDEX CONCURRENTLY cannot run inside an explicit transaction block.
samples/risky/001_risky_checkout_changes.sql:7 [warn] PG102 Adding a NOT NULL column in one migration can lock or fail on existing rows.
samples/risky/001_risky_checkout_changes.sql:10 [warn] PG103 Adding a foreign key without NOT VALID can scan and lock existing data.
samples/risky/001_risky_checkout_changes.sql:14 [error] PG004 UPDATE/DELETE without WHERE may rewrite the whole table.
samples/risky/001_risky_checkout_changes.sql:16 [error] PG002 DROP COLUMN can permanently remove production data.
samples/risky/001_risky_checkout_changes.sql:18 [error] PG001 DROP TABLE is destructive.
```

## JSON output

```bash
go run ./cmd/migrationsafe -path samples/risky -format json
```

Use JSON output when wiring the tool into review bots or CI annotations.

## CI behavior

The CLI exits with code `2` when error findings are present. Add
`-fail-on-warnings` if warnings should also fail a pipeline.

```bash
go build -o bin/migrationsafe ./cmd/migrationsafe
./bin/migrationsafe -path ./migrations -fail-on-warnings
```

For quick manual checks, `go run ./cmd/migrationsafe ...` also prints
`exit status 2`, although `go run` itself may return `1` depending on platform.

## Why this is useful in interviews

This project gives backend interviewers concrete questions to ask:

- Why is `CREATE INDEX CONCURRENTLY` special in PostgreSQL?
- How would you deploy a new `NOT NULL` column on a large table?
- Why add a foreign key as `NOT VALID` before validation?
- What should a migration checker return to CI?
- Where would a real SQL parser or database shadow plan fit next?

That makes it a stronger backend signal than another CRUD service: it touches
data correctness, operational risk, deployment review, deterministic tooling,
and CI integration.

## Tech

Go 1.26, deterministic SQL statement scanner, rule engine, text/JSON output,
unit tests, GitHub Actions, Docker.

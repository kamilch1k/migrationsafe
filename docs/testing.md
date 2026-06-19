# Testing migrationsafe

The repository includes safe and risky synthetic migrations, so the CLI can be
verified without a real database.

## Unit tests

```bash
go test ./...
```

The tests cover:

- splitting SQL statements while ignoring comments and string literals
- PostgreSQL dollar-quoted function bodies
- transaction-aware `CREATE INDEX CONCURRENTLY` detection
- destructive DDL findings
- safe migrations that should not produce findings

## Safe sample

```bash
go run ./cmd/migrationsafe -path samples/safe
```

Expected summary:

```text
files=1 statements=3 errors=0 warnings=0
```

## Risky sample

```bash
go run ./cmd/migrationsafe -path samples/risky
```

Expected summary:

```text
files=1 statements=8 errors=4 warnings=2
```

Expected findings:

- `PG005` for `CREATE INDEX CONCURRENTLY` inside a transaction
- `PG102` for adding a `NOT NULL` column in one step
- `PG103` for adding a foreign key without `NOT VALID`
- `PG004` for `UPDATE` without `WHERE`
- `PG002` for `DROP COLUMN`
- `PG001` for `DROP TABLE`

## Exact exit code

Build the binary when exact exit-code behavior matters:

```bash
go build -o bin/migrationsafe ./cmd/migrationsafe
./bin/migrationsafe -path samples/risky
```

The compiled binary should exit with code `2` when error findings are present.

## JSON output

```bash
go run ./cmd/migrationsafe -path samples/risky -format json
```

The JSON report includes file path, line, statement number, rule ID, severity,
message, and hint for each finding.

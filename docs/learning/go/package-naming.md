# Go packages and naming

Go groups related files into packages. In LedgerFlow, `internal/store/gen` contains
the generated database queries, and `internal/handler` contains the HTTP handlers.
Grouping code this way lets files in a package share helpers and gives callers a
clear place to find the functions they need.

## What Go enforces

- Regular Go files built together in one directory must declare the same package
  name. A `_test.go` file can also use a separate test package such as `gen_test`.
- Files in the same package can use each other's declarations directly. To call a
  function from another package, import its path and use its exported name. For
  example, `Health` is exported and `writeProblem` is private to `handler`.
- The import path identifies the package. Two directories can both declare
  `package handler` and still be separate packages.

## What engineers usually do

Match the package name to the last part of its import path so readers can predict
the name used in code. The path and name can differ for a reason. `math/rand/v2`
uses `/v2` in the path so both versions can coexist, and keeps `rand` for calls
like `rand.IntN(10)`. Segment's `kafka-go` repository declares `package kafka`,
which is a valid Go identifier and reads clearly in `kafka.NewReader(...)`.

## LedgerFlow example

Putting a file that declares `package handler` inside `internal/store/gen/`
causes `found packages gen and handler`. Go sees both declarations in the same
directory. A file in `gen/` should declare `package gen` and can then call `New`
from [db.go](../../../backend/internal/store/gen/db.go) directly. A caller in
another package imports `ledgerflow/backend/internal/store/gen` and writes
`gen.New(pool)`.

The package name is set in [sqlc.yaml](../../../backend/sqlc.yaml). If it ever
changes, regenerate the Go files from that configuration.

- [Go's package naming guide](https://go.dev/blog/package-names)
- [Why Go added `math/rand/v2`](https://go.dev/blog/randv2)
- [Segment's Kafka package](https://pkg.go.dev/github.com/segmentio/kafka-go)

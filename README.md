# Instant Snapshot Testing in Go

Concise repo to back the talk on instant snapshot testing in Go.

## Prep
- `go mod download`

## Talk Runbook
- **Golden master pain** — show `server_manual_test.go` then run `go test -run TestUserProfileEndpoint_Manual` to surface the brittle field-by-field assertions. Optional: `go run server.go -seed 42` and `curl http://localhost:8080/user/profile` to reveal the data shape.
- **Inline snapshots with autogold** — switch to `go test -run TestUserProfileEndpoint_Autogold` (file snapshot) and `go test -run TestUserProfileEndpoint_AutogoldInline` (inline snapshot). Point at the generated `testdata/` diff or inline literal for the “aha”.
- **Autogold feature tour** — cover the worklog examples: file snapshots (`go test -run TestSummarizeWorklog_FileSnapshot`), inline snapshots (`go test -run TestSummarizeWorklog_InlineSnapshot`), and table-driven snapshots (`go test -run TestSummarizeWorklog_TableDrivenSnapshots`).
- **CLI snapshot demo (cram)** — run `cram tests/greet.t` to capture CLI output directly in the test file.

## Updating Snapshots
- `go test ./... -update` refreshes every autogold expectation when the behaviour legitimately changes.

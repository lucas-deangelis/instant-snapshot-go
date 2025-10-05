# Instant Snapshot Testing in Go - Talk Examples

Examples for a talk on snapshot testing in Go, demonstrating the evolution from manual assertions to golden master testing with autogold.

## Setup

Install dependencies:

```bash
go mod download
```

## Running the Server

Start the HTTP server with a specific seed for deterministic responses:

```bash
go run server.go -seed 42
```

The server will start on `http://localhost:8080`. Test it:

```bash
curl http://localhost:8080/user/profile
```

You can change the seed to generate different (but still deterministic) data:

```bash
go run server.go -seed 123
```

## Running the Tests

### Manual Test (The Hard Way)

This test manually asserts every single field of the response:

```bash
go test -v -run TestUserProfileEndpoint_Manual
```

**Problem**: 25+ lines of tedious assertions that need updating whenever the data changes!

### Autogold Golden Master Test (The Easy Way)

This test uses autogold to automatically capture and compare the response:

```bash
go test -v -run TestUserProfileEndpoint_Autogold
```

**First run**: Creates a golden file in `testdata/`
**Subsequent runs**: Compares against the golden file

To update the golden file when expectations change:

```bash
go test -v -run TestUserProfileEndpoint_Autogold -update
```

**Benefits**:
- No manual assertions needed!
- Golden file is human-readable
- Easy to review changes in version control

## Talk Flow

1. Show the complex `UserProfile` struct with 15+ fields
2. Run the manual test - highlight how painful it is to write
3. Introduce autogold as the solution
4. Run the autogold test - show how simple it is
5. Show the generated golden file in `testdata/`
6. Demo updating the golden file with `-update` flag

Enjoy your talk in Lyon! 🦁

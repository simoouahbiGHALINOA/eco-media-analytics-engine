# ECO Media Analytics Engine

A Go analytics core for media catalogs, platform releases, audience events, and content trends.

## Capabilities

- Maintain a typed media catalog and publish items to release platforms.
- Record timestamped impressions, plays, and completions with per-event watch time.
- Calculate per-title impressions, plays, completions, completion rate, watch minutes, and unique viewers over a time window.
- Rank top content by plays, then watch time, with deterministic tie-breaking.
- Query a release calendar over an explicit time window.

Analytics windows use an inclusive start and exclusive end (`[from, to)`), so adjacent reporting windows do not double count boundary events. Trend limit `0` returns all matching titles; a positive limit caps results.

## Run the demonstration

```powershell
go run ./cmd/demo
```

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Architecture

The `internal/analyticsengine` package is a thread-safe in-memory domain service; see the [architecture guide](docs/architecture.md) and [project page](docs/index.html). Events and releases are keyed by unique IDs, and analytics are computed on demand from the bounded query window.

This starter does not ingest from external streaming platforms or persist records to a database. Integrations can translate provider events into the typed domain model.

# Architecture

## Domain model

`internal/analyticsengine` owns a media catalog, releases, and audience events. Catalog upserts require a stable ID, title, format, and positive duration. A release must reference a catalog item and have a unique ID. Audience events require a known content item, unique ID, viewer, timestamp, a supported event type (`impression`, `play`, or `complete`), and nonnegative watch time.

The engine is safe for concurrent callers: writes run under an exclusive mutex and queries take a read lock. The storage maps are private; catalog and release queries return sorted slices. No storage adapter or provider-specific ingestion code is coupled to the domain package.

## Metrics and trends

All time windows are half-open: `from <= event time < to`. Per-content metrics count event types, sum reported watch minutes, count distinct viewers, and compute `completions / plays` (zero when no plays occurred). Trends include titles with at least one event and sort by plays descending, watch minutes descending, then content ID ascending. A positive limit truncates the result; zero returns all matching content.

The release calendar applies the same window convention and sorts releases chronologically with ID as a tie-breaker.

## Execution and validation

`cmd/demo` records a sample catalog item, release, and audience activity, then prints ranked metrics. Unit tests cover aggregation, boundaries, releases, ranking, limits, and invalid/duplicate records. CI runs `gofmt`, `go vet`, `go test`, `go build`, and the demonstration.

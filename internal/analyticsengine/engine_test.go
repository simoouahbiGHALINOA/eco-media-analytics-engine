package analyticsengine

import (
	"errors"
	"testing"
	"time"
)

func TestCatalogReleaseAndAudienceMetrics(t *testing.T) {
	engine := New()
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(7 * 24 * time.Hour)
	if err := engine.UpsertCatalogItem(CatalogItem{
		ID: "film-1", Title: "The Green Frontier", Format: "film", DurationMinutes: 92,
	}); err != nil {
		t.Fatal(err)
	}
	if err := engine.PublishRelease(Release{
		ID: "release-1", ContentID: "film-1", Platform: "web", ReleasedAt: from.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	events := []AudienceEvent{
		{ID: "impression-1", ContentID: "film-1", ViewerID: "viewer-a", Type: "impression", OccurredAt: from.Add(time.Hour)},
		{ID: "play-1", ContentID: "film-1", ViewerID: "viewer-a", Type: "play", OccurredAt: from.Add(2 * time.Hour), WatchMinutes: 25},
		{ID: "complete-1", ContentID: "film-1", ViewerID: "viewer-a", Type: "complete", OccurredAt: from.Add(3 * time.Hour), WatchMinutes: 67},
		{ID: "play-2", ContentID: "film-1", ViewerID: "viewer-b", Type: "play", OccurredAt: from.Add(4 * time.Hour), WatchMinutes: 30},
		{ID: "outside-window", ContentID: "film-1", ViewerID: "viewer-c", Type: "play", OccurredAt: to},
	}
	for _, event := range events {
		if err := engine.RecordAudienceEvent(event); err != nil {
			t.Fatal(err)
		}
	}
	metrics, err := engine.Metrics("film-1", from, to)
	if err != nil {
		t.Fatal(err)
	}
	want := Metrics{
		ContentID: "film-1", Impressions: 1, Plays: 2, Completions: 1,
		WatchMinutes: 122, UniqueViewers: 2, CompletionRate: 0.5,
	}
	if metrics != want {
		t.Fatalf("Metrics() = %+v, want %+v", metrics, want)
	}
	releases, err := engine.ReleaseCalendar(from, to)
	if err != nil || len(releases) != 1 || releases[0].ID != "release-1" {
		t.Fatalf("ReleaseCalendar() = %+v, %v; want release-1", releases, err)
	}
	if catalog := engine.Catalog(); len(catalog) != 1 || catalog[0].ID != "film-1" {
		t.Fatalf("Catalog() = %+v, want film-1", catalog)
	}
}

func TestTrendsAreRankedAndLimited(t *testing.T) {
	engine := New()
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)
	for _, item := range []CatalogItem{
		{ID: "a", Title: "A", Format: "series", DurationMinutes: 20},
		{ID: "b", Title: "B", Format: "podcast", DurationMinutes: 30},
		{ID: "c", Title: "C", Format: "film", DurationMinutes: 90},
	} {
		if err := engine.UpsertCatalogItem(item); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"a-1", "a-2", "a-3"} {
		if err := engine.RecordAudienceEvent(AudienceEvent{
			ID: id, ContentID: "a", ViewerID: "viewer",
			Type: "play", OccurredAt: from.Add(time.Hour),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := engine.RecordAudienceEvent(AudienceEvent{
		ID: "b-1", ContentID: "b", ViewerID: "viewer", Type: "impression", OccurredAt: from,
	}); err != nil {
		t.Fatal(err)
	}
	trends, err := engine.Trends(from, to, 1)
	if err != nil || len(trends) != 1 || trends[0].ContentID != "a" {
		t.Fatalf("Trends() = %+v, %v; want only a", trends, err)
	}
}

func TestMediaAnalyticsRejectsInvalidAndUnknownRecords(t *testing.T) {
	engine := New()
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	if err := engine.UpsertCatalogItem(CatalogItem{ID: "film", Title: "Film", Format: "film", DurationMinutes: 90}); err != nil {
		t.Fatal(err)
	}
	valid := AudienceEvent{ID: "event", ContentID: "film", ViewerID: "viewer", Type: "play", OccurredAt: from}
	invalid := valid
	invalid.WatchMinutes = -1
	if err := engine.RecordAudienceEvent(invalid); !errors.Is(err, ErrInvalid) {
		t.Fatalf("RecordAudienceEvent() error = %v, want invalid event", err)
	}
	if err := engine.RecordAudienceEvent(valid); err != nil {
		t.Fatal(err)
	}
	if err := engine.RecordAudienceEvent(valid); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("RecordAudienceEvent() error = %v, want duplicate event", err)
	}
	if err := engine.PublishRelease(Release{
		ID: "unknown", ContentID: "missing", Platform: "web", ReleasedAt: from,
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("PublishRelease() error = %v, want unknown content", err)
	}
	if _, err := engine.Metrics("film", to, from); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Metrics() error = %v, want invalid window", err)
	}
	if _, err := engine.Trends(from, to, -1); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Trends() error = %v, want invalid limit", err)
	}
}

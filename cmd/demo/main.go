package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-media-analytics-engine/internal/analyticsengine"
)

func main() {
	engine := analyticsengine.New()
	now := time.Now().UTC()
	if err := engine.UpsertCatalogItem(analyticsengine.CatalogItem{
		ID: "documentary-1", Title: "Life Along the Coast", Format: "documentary", DurationMinutes: 54,
	}); err != nil {
		log.Fatal(err)
	}
	if err := engine.PublishRelease(analyticsengine.Release{
		ID: "release-1", ContentID: "documentary-1", Platform: "eco-stream", ReleasedAt: now,
	}); err != nil {
		log.Fatal(err)
	}
	for _, event := range []analyticsengine.AudienceEvent{
		{ID: "impression-1", ContentID: "documentary-1", ViewerID: "viewer-1", Type: "impression", OccurredAt: now},
		{ID: "play-1", ContentID: "documentary-1", ViewerID: "viewer-1", Type: "play", OccurredAt: now, WatchMinutes: 42},
		{ID: "complete-1", ContentID: "documentary-1", ViewerID: "viewer-1", Type: "complete", OccurredAt: now, WatchMinutes: 12},
	} {
		if err := engine.RecordAudienceEvent(event); err != nil {
			log.Fatal(err)
		}
	}
	trends, err := engine.Trends(now.Add(-time.Hour), now.Add(time.Hour), 10)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Media audience trends: %+v\n", trends)
}

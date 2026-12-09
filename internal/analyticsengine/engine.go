package analyticsengine

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

var (
	ErrInvalid   = errors.New("invalid media analytics operation")
	ErrNotFound  = errors.New("media catalog item not found")
	ErrDuplicate = errors.New("duplicate media record")
)

type CatalogItem struct {
	ID              string
	Title           string
	Format          string
	DurationMinutes int
}

type AudienceEvent struct {
	ID           string
	ContentID    string
	ViewerID     string
	Type         string
	OccurredAt   time.Time
	WatchMinutes float64
}

type Release struct {
	ID         string
	ContentID  string
	Platform   string
	ReleasedAt time.Time
}

type Metrics struct {
	ContentID      string
	Impressions    int
	Plays          int
	Completions    int
	WatchMinutes   float64
	UniqueViewers  int
	CompletionRate float64
}

type Engine struct {
	mu       sync.RWMutex
	catalog  map[string]CatalogItem
	events   map[string]AudienceEvent
	releases map[string]Release
}

func New() *Engine {
	return &Engine{
		catalog:  make(map[string]CatalogItem),
		events:   make(map[string]AudienceEvent),
		releases: make(map[string]Release),
	}
}

func (e *Engine) UpsertCatalogItem(item CatalogItem) error {
	if item.ID == "" || item.Title == "" || item.Format == "" || item.DurationMinutes <= 0 {
		return fmt.Errorf("%w: catalog id, title, format, and positive duration are required", ErrInvalid)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.catalog[item.ID] = item
	return nil
}

func (e *Engine) PublishRelease(release Release) error {
	if release.ID == "" || release.ContentID == "" || release.Platform == "" || release.ReleasedAt.IsZero() {
		return fmt.Errorf("%w: release id, content id, platform, and release time are required", ErrInvalid)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.catalog[release.ContentID]; !ok {
		return ErrNotFound
	}
	if _, exists := e.releases[release.ID]; exists {
		return fmt.Errorf("%w: release %q", ErrDuplicate, release.ID)
	}
	e.releases[release.ID] = release
	return nil
}

func (e *Engine) RecordAudienceEvent(event AudienceEvent) error {
	if event.ID == "" || event.ContentID == "" || event.ViewerID == "" || event.OccurredAt.IsZero() {
		return fmt.Errorf("%w: event id, content id, viewer id, and event time are required", ErrInvalid)
	}
	if event.WatchMinutes < 0 {
		return fmt.Errorf("%w: watch minutes cannot be negative", ErrInvalid)
	}
	switch event.Type {
	case "impression", "play", "complete":
	default:
		return fmt.Errorf("%w: unsupported audience event type %q", ErrInvalid, event.Type)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.catalog[event.ContentID]; !ok {
		return ErrNotFound
	}
	if _, exists := e.events[event.ID]; exists {
		return fmt.Errorf("%w: audience event %q", ErrDuplicate, event.ID)
	}
	e.events[event.ID] = event
	return nil
}

func (e *Engine) Metrics(contentID string, from, to time.Time) (Metrics, error) {
	if contentID == "" {
		return Metrics{}, fmt.Errorf("%w: content id is required", ErrInvalid)
	}
	if err := validateWindow(from, to); err != nil {
		return Metrics{}, err
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if _, ok := e.catalog[contentID]; !ok {
		return Metrics{}, ErrNotFound
	}
	return e.metricsLocked(contentID, from, to), nil
}

func (e *Engine) Trends(from, to time.Time, limit int) ([]Metrics, error) {
	if err := validateWindow(from, to); err != nil {
		return nil, err
	}
	if limit < 0 {
		return nil, fmt.Errorf("%w: trend limit cannot be negative", ErrInvalid)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	trends := make([]Metrics, 0, len(e.catalog))
	for contentID := range e.catalog {
		metric := e.metricsLocked(contentID, from, to)
		if metric.Impressions+metric.Plays+metric.Completions > 0 {
			trends = append(trends, metric)
		}
	}
	sort.Slice(trends, func(i, j int) bool {
		if trends[i].Plays != trends[j].Plays {
			return trends[i].Plays > trends[j].Plays
		}
		if trends[i].WatchMinutes != trends[j].WatchMinutes {
			return trends[i].WatchMinutes > trends[j].WatchMinutes
		}
		return trends[i].ContentID < trends[j].ContentID
	})
	if limit > 0 && len(trends) > limit {
		trends = trends[:limit]
	}
	return trends, nil
}

func (e *Engine) Catalog() []CatalogItem {
	e.mu.RLock()
	defer e.mu.RUnlock()
	items := make([]CatalogItem, 0, len(e.catalog))
	for _, item := range e.catalog {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}

func (e *Engine) ReleaseCalendar(from, to time.Time) ([]Release, error) {
	if err := validateWindow(from, to); err != nil {
		return nil, err
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	releases := make([]Release, 0)
	for _, release := range e.releases {
		if !release.ReleasedAt.Before(from) && release.ReleasedAt.Before(to) {
			releases = append(releases, release)
		}
	}
	sort.Slice(releases, func(i, j int) bool {
		if releases[i].ReleasedAt.Equal(releases[j].ReleasedAt) {
			return releases[i].ID < releases[j].ID
		}
		return releases[i].ReleasedAt.Before(releases[j].ReleasedAt)
	})
	return releases, nil
}

func (e *Engine) metricsLocked(contentID string, from, to time.Time) Metrics {
	metric := Metrics{ContentID: contentID}
	viewers := make(map[string]struct{})
	for _, event := range e.events {
		if event.ContentID != contentID || event.OccurredAt.Before(from) || !event.OccurredAt.Before(to) {
			continue
		}
		viewers[event.ViewerID] = struct{}{}
		metric.WatchMinutes += event.WatchMinutes
		switch event.Type {
		case "impression":
			metric.Impressions++
		case "play":
			metric.Plays++
		case "complete":
			metric.Completions++
		}
	}
	metric.UniqueViewers = len(viewers)
	if metric.Plays > 0 {
		metric.CompletionRate = float64(metric.Completions) / float64(metric.Plays)
	}
	return metric
}

func validateWindow(from, to time.Time) error {
	if from.IsZero() || to.IsZero() || !from.Before(to) {
		return fmt.Errorf("%w: analytics window must have a start before its end", ErrInvalid)
	}
	return nil
}

package event

import "time"

// Type defines the event category.
type Type string

const (
EventIngested Type = "ingested"
EventDeleted  Type = "deleted"
EventImported Type = "imported"
)

// Payload represents an ingestion lifecycle event.
type Payload struct {
Type      Type                   `json:"type"`
Dataset   string                 `json:"dataset"`
EntityID  string                 `json:"entity_id,omitempty"`
Version   int64                  `json:"version,omitempty"`
Timestamp time.Time              `json:"timestamp"`
Metadata  map[string]interface{} `json:"metadata,omitempty"`
Count     int                    `json:"count,omitempty"`
}

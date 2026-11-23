package audit

import "encoding/json"

// Entry is one append-only audit event written by a service layer.
type Entry struct {
	ActorUserID *string
	ActorLabel  string
	Action      string
	EntityType  string
	EntityID    string
	OldValue    json.RawMessage
	NewValue    json.RawMessage
	Source      string
}

package domain

import "time"

// AgentMemory represents the persistent memory of an agent for a specific subject.
type AgentMemory struct {
	ID          string
	AgentName   AgentName
	ClinicID    string
	SubjectID   string
	SubjectType string
	ShortTerm   map[string]interface{}
	LongTerm    []MemoryEntry
	UpdatedAt   time.Time
}

// MemoryEntry represents a single entry in the agent's long-term memory.
type MemoryEntry struct {
	Content   string
	Embedding []float32
	Metadata  map[string]interface{}
	CreatedAt time.Time
}

// MemoryEntryData is a serializable representation of a memory entry.
type MemoryEntryData struct {
	ID        string                 `json:"id"`
	MemoryID  string                 `json:"memory_id"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
}

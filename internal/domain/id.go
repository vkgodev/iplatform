package domain

import "github.com/google/uuid"

// ID — типобезопасный идентификатор.
type ID = uuid.UUID

// NewID генерирует UUIDv7
func NewID() (ID, error) {
	return uuid.NewV7()
}

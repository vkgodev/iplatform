package domain

import "time"

// Timestamps встраивается в модели, у которых есть created_at / updated_at.
type Timestamps struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SoftDelete — отдельная структура, потому что не все сущности удаляются мягко.
type SoftDelete struct {
	DeletedAt *time.Time // nil = запись жива
}

// IsDeleted — проверка.
func (s SoftDelete) IsDeleted() bool { return s.DeletedAt != nil }

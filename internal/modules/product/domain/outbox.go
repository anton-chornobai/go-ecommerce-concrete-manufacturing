package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProductImageOutbox struct {
	ID        uuid.UUID
	Position  int
	Key       string
	CreatedAt time.Time
}
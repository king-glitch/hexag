package ports

import "time"

// Example is a starter entity — rename it (and the example/ repository,
// service, and route package) to your first real domain model, or delete it
// once you've added your own.
type Example struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

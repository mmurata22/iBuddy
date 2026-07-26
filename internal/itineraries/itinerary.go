package itineraries

import "time"

type Itinerary struct {
	ID          int64
	LocalID     int64
	Title       string
	Description string
	City        string
	IsPublished bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Stops       []Stop
}

type Stop struct {
	ID          int64
	Name        string
	Description string
	OrderIndex  int
}

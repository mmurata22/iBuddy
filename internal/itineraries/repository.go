package itineraries

import (
	"context"
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("itinerary not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type CreateInput struct {
	LocalID     int64
	Title       string
	Description string
	City        string
	IsPublished bool
	Stops       []Stop
}

func (r *Repository) Create(ctx context.Context, in CreateInput) (*Itinerary, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO itineraries (local_id, title, description, city, is_published)
		VALUES (?, ?, ?, ?, ?)`,
		in.LocalID, in.Title, in.Description, in.City, in.IsPublished,
	)
	if err != nil {
		return nil, err
	}

	itineraryID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	for i, stop := range in.Stops {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO itinerary_stops (itinerary_id, name, description, order_index)
			VALUES (?, ?, ?, ?)`,
			itineraryID, stop.Name, stop.Description, i,
		); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetByID(ctx, itineraryID)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Itinerary, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, local_id, title, description, city, is_published, created_at, updated_at
		FROM itineraries WHERE id = ?`, id)

	it, err := scanItinerary(row)
	if err != nil {
		return nil, err
	}

	stops, err := r.stopsFor(ctx, id)
	if err != nil {
		return nil, err
	}
	it.Stops = stops

	return it, nil
}

// ListByCity returns only published itineraries - drafts don't show up in
// city browsing, though they're still directly fetchable by ID via GetByID.
func (r *Repository) ListByCity(ctx context.Context, city string) ([]Itinerary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, local_id, title, description, city, is_published, created_at, updated_at
		FROM itineraries WHERE city = ? AND is_published = TRUE
		ORDER BY created_at DESC`, city)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []Itinerary
	for rows.Next() {
		it, err := scanItineraryRows(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *it)
	}
	return list, rows.Err()
}

func (r *Repository) stopsFor(ctx context.Context, itineraryID int64) ([]Stop, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, order_index FROM itinerary_stops
		WHERE itinerary_id = ? ORDER BY order_index`, itineraryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stops []Stop
	for rows.Next() {
		var s Stop
		var description sql.NullString
		if err := rows.Scan(&s.ID, &s.Name, &description, &s.OrderIndex); err != nil {
			return nil, err
		}
		s.Description = description.String
		stops = append(stops, s)
	}
	return stops, rows.Err()
}

func scanItinerary(row *sql.Row) (*Itinerary, error) {
	var it Itinerary
	var description sql.NullString
	err := row.Scan(&it.ID, &it.LocalID, &it.Title, &description, &it.City, &it.IsPublished, &it.CreatedAt, &it.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	it.Description = description.String
	return &it, nil
}

func scanItineraryRows(rows *sql.Rows) (*Itinerary, error) {
	var it Itinerary
	var description sql.NullString
	if err := rows.Scan(&it.ID, &it.LocalID, &it.Title, &description, &it.City, &it.IsPublished, &it.CreatedAt, &it.UpdatedAt); err != nil {
		return nil, err
	}
	it.Description = description.String
	return &it, nil
}

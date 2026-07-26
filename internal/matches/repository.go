package matches

import (
	"context"
	"database/sql"
	"errors"
)

// ProfileAttributes is what the matching algorithm needs about one user.
type ProfileAttributes struct {
	UserID      int64
	DisplayName string
	City        string
	LanguageIDs []int64
	InterestIDs []int64
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// GetProfileAttributes loads one user's profile attributes. If they haven't
// filled out a profile yet, it returns a zero-value result rather than an
// error - matching should still degrade gracefully, not hard-fail.
func (r *Repository) GetProfileAttributes(ctx context.Context, userID int64) (ProfileAttributes, error) {
	attrs := ProfileAttributes{UserID: userID}

	var city sql.NullString
	row := r.db.QueryRowContext(ctx, `SELECT display_name, city FROM profiles WHERE user_id = ?`, userID)
	if err := row.Scan(&attrs.DisplayName, &city); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return attrs, nil
		}
		return attrs, err
	}
	attrs.City = city.String

	langIDs, err := queryIDs(ctx, r.db, `SELECT language_id FROM profile_languages WHERE profile_user_id = ?`, userID)
	if err != nil {
		return attrs, err
	}
	attrs.LanguageIDs = langIDs

	interestIDs, err := queryIDs(ctx, r.db, `SELECT interest_id FROM profile_interests WHERE profile_user_id = ?`, userID)
	if err != nil {
		return attrs, err
	}
	attrs.InterestIDs = interestIDs

	return attrs, nil
}

// ListCandidateLocals loads profile attributes for every local with a
// profile, except excludeUserID. Locals with no profile row are skipped -
// there's nothing to score them on.
func (r *Repository) ListCandidateLocals(ctx context.Context, excludeUserID int64) ([]ProfileAttributes, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT u.id, p.display_name, p.city
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		WHERE u.role = 'local' AND u.id != ?`, excludeUserID)
	if err != nil {
		return nil, err
	}

	var candidates []ProfileAttributes
	for rows.Next() {
		var c ProfileAttributes
		var city sql.NullString
		if err := rows.Scan(&c.UserID, &c.DisplayName, &city); err != nil {
			rows.Close()
			return nil, err
		}
		c.City = city.String
		candidates = append(candidates, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	for i := range candidates {
		langIDs, err := queryIDs(ctx, r.db, `SELECT language_id FROM profile_languages WHERE profile_user_id = ?`, candidates[i].UserID)
		if err != nil {
			return nil, err
		}
		candidates[i].LanguageIDs = langIDs

		interestIDs, err := queryIDs(ctx, r.db, `SELECT interest_id FROM profile_interests WHERE profile_user_id = ?`, candidates[i].UserID)
		if err != nil {
			return nil, err
		}
		candidates[i].InterestIDs = interestIDs
	}

	return candidates, nil
}

func queryIDs(ctx context.Context, db *sql.DB, query string, arg int64) ([]int64, error) {
	rows, err := db.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

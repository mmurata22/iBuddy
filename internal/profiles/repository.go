package profiles

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

var ErrNotFound = errors.New("profile not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Upsert replaces the caller's profile - display name, bio, city, and the
// full set of languages/interests - in a single transaction. Language codes
// and interest names that don't exist yet in the lookup tables are created
// on the fly, since no seed data is loaded for those tables.
func (r *Repository) Upsert(ctx context.Context, p Profile) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO profiles (user_id, display_name, bio, city)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE display_name = VALUES(display_name), bio = VALUES(bio), city = VALUES(city)`,
		p.UserID, p.DisplayName, p.Bio, p.City,
	)
	if err != nil {
		return err
	}

	languageIDs, err := findOrCreateLanguageIDs(ctx, tx, p.Languages)
	if err != nil {
		return err
	}
	if err := replaceProfileLanguages(ctx, tx, p.UserID, languageIDs); err != nil {
		return err
	}

	interestIDs, err := findOrCreateInterestIDs(ctx, tx, p.Interests)
	if err != nil {
		return err
	}
	if err := replaceProfileInterests(ctx, tx, p.UserID, interestIDs); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) GetByUserID(ctx context.Context, userID int64) (*Profile, error) {
	p := Profile{UserID: userID}

	var bio, city sql.NullString
	row := r.db.QueryRowContext(ctx, `SELECT display_name, bio, city FROM profiles WHERE user_id = ?`, userID)
	if err := row.Scan(&p.DisplayName, &bio, &city); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.Bio = bio.String
	p.City = city.String

	languages, err := queryStrings(ctx, r.db, `
		SELECT l.code FROM profile_languages pl
		JOIN languages l ON l.id = pl.language_id
		WHERE pl.profile_user_id = ? ORDER BY l.code`, userID)
	if err != nil {
		return nil, err
	}
	p.Languages = languages

	interests, err := queryStrings(ctx, r.db, `
		SELECT i.name FROM profile_interests pi
		JOIN interests i ON i.id = pi.interest_id
		WHERE pi.profile_user_id = ? ORDER BY i.name`, userID)
	if err != nil {
		return nil, err
	}
	p.Interests = interests

	return &p, nil
}

func findOrCreateLanguageIDs(ctx context.Context, tx *sql.Tx, codes []string) ([]int64, error) {
	ids := make([]int64, 0, len(codes))
	for _, raw := range codes {
		code := strings.TrimSpace(raw)
		if code == "" {
			continue
		}

		var id int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM languages WHERE code = ?`, code).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			res, insertErr := tx.ExecContext(ctx, `INSERT INTO languages (code, name) VALUES (?, ?)`, code, code)
			if insertErr != nil {
				return nil, insertErr
			}
			if id, err = res.LastInsertId(); err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}
	return ids, nil
}

func findOrCreateInterestIDs(ctx context.Context, tx *sql.Tx, names []string) ([]int64, error) {
	ids := make([]int64, 0, len(names))
	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}

		var id int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM interests WHERE name = ?`, name).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			res, insertErr := tx.ExecContext(ctx, `INSERT INTO interests (name) VALUES (?)`, name)
			if insertErr != nil {
				return nil, insertErr
			}
			if id, err = res.LastInsertId(); err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}

		ids = append(ids, id)
	}
	return ids, nil
}

func replaceProfileLanguages(ctx context.Context, tx *sql.Tx, userID int64, languageIDs []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM profile_languages WHERE profile_user_id = ?`, userID); err != nil {
		return err
	}
	for _, id := range languageIDs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO profile_languages (profile_user_id, language_id) VALUES (?, ?)`, userID, id); err != nil {
			return err
		}
	}
	return nil
}

func replaceProfileInterests(ctx context.Context, tx *sql.Tx, userID int64, interestIDs []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM profile_interests WHERE profile_user_id = ?`, userID); err != nil {
		return err
	}
	for _, id := range interestIDs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO profile_interests (profile_user_id, interest_id) VALUES (?, ?)`, userID, id); err != nil {
			return err
		}
	}
	return nil
}

func queryStrings(ctx context.Context, db *sql.DB, query string, arg int64) ([]string, error) {
	rows, err := db.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var values []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, rows.Err()
}

package city

import (
	"context"
	"database/sql"
	"fmt"
)

type Repository interface {
	Read(ctx context.Context) ([]*City, error)
	ReadByOrigin(ctx context.Context, id int) ([]*City, error)
}

type sqliteRepo struct {
	db *sql.DB
}

func NewSqliteRepo(db *sql.DB) Repository {
	return &sqliteRepo{db}
}

func (r *sqliteRepo) Read(ctx context.Context) ([]*City, error) {
	const q = `
		SELECT * FROM Ciudad;
	`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("Query error: %w", err)
	}
	defer rows.Close()

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Error while iterating over rows: %v", err)
	}

	cities := []*City{}
	for rows.Next() {
		city := &City{}
		if err := rows.Scan(
			&city.CityID,
			&city.Name,
		); err != nil {
			return nil, fmt.Errorf("Error while scanning row: %v", err)
		}

		cities = append(cities, city)
	}

	return cities, nil
}

func (r *sqliteRepo) ReadByOrigin(ctx context.Context, id int) ([]*City, error) {
	return nil, nil
}

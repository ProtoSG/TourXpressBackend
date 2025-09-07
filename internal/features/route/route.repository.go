package route

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/ProtoSG/TourXpressBackend/internal/features/city"
)

type Repository interface {
	ReadCitiesOrigin(ctx context.Context) ([]*city.City, error)
	ReadCitiesDestination(ctx context.Context, idCityOrigin int) ([]*city.City, error)
}

type SqliteRepo struct {
	db *sql.DB
}

func NewSqliteRepo(db *sql.DB) Repository {
	return &SqliteRepo{db}
}

func (r *SqliteRepo) ReadCitiesOrigin(ctx context.Context) ([]*city.City, error) {
	const q = `
		SELECT
			c.id_ciudad,
			c.nombre
		FROM Ruta r 
		INNER JOIN Ciudad c ON r.id_ciudad_origen = c.id_ciudad;
	`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("Query error: %w", err)
	}
	defer rows.Close()

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Error while iterating over rows: %w", err)
	}

	cities := []*city.City{}
	for rows.Next() {
		city := &city.City{}
		if err := rows.Scan(
			&city.CityID,
			&city.Name,
		); err != nil {
			return nil, fmt.Errorf("Error while scanning row: %w", err)
		}

		cities = append(cities, city)
	}

	return cities, nil
}

func (r *SqliteRepo) ReadCitiesDestination(ctx context.Context, idCityOrigin int) ([]*city.City, error) {
	const q = `
		SELECT 
			c.id_ciudad,
			c.nombre
		FROM Ruta r 
		INNER JOIN Ciudad c ON r.id_ciudad_destino = c.id_ciudad
		WHERE r.id_ciudad_origen = ?
	`

	rows, err := r.db.QueryContext(ctx, q, idCityOrigin)
	if err != nil {
		return nil, fmt.Errorf("Query error: %w", err)
	}
	defer rows.Close()

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Error while iterating over rows: %w", err)
	}

	cities := []*city.City{}
	for rows.Next() {
		city := &city.City{}
		if err := rows.Scan(
			&city.CityID,
			&city.Name,
		); err != nil {
			return nil, fmt.Errorf("Error while scanning row: %w", err)
		}

		cities = append(cities, city)
	}

	return cities, nil
}

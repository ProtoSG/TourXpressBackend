package seat

import (
	"context"
	"database/sql"
)

type Repository interface {
	ReadByIdBus(ctx context.Context, id int) ([]*Seat, error)
}

type SqliteRepo struct {
	db *sql.DB
}

func NewSqliteRepo(db *sql.DB) Repository {
	return &SqliteRepo{db}
}

func (this *SqliteRepo) ReadByIdBus(ctx context.Context, id int) ([]*Seat, error) {
	stmt, err := this.db.PrepareContext(ctx, `
    SELECT 
      a.id_asiento,
      a.id_bus,
      a.numero_asiento,
      a.piso,
      a.precio,
      a.disponibilidad
    FROM Asiento a
    INNER JOIN Bus b ON a.id_bus = b.id_bus
    WHERE b.id_bus = ?;
  `)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query(id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var asientos []*Seat

	for rows.Next() {
		asiento := &Seat{}
		if err := rows.Scan(
			&asiento.SeatID,
			&asiento.BusID,
			&asiento.SeatNumber,
			&asiento.Floor,
			&asiento.Price,
			&asiento.Availability,
		); err != nil {
			return nil, err
		}
		asientos = append(asientos, asiento)
	}

	return asientos, nil
}

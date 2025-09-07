package trip

import (
	"context"
	"database/sql"
)

type Repository interface {
	GetByOriginDestinationAndDate(ctx context.Context, originId, destinationId int, date string) ([]*TripResponse, error)
}

type SqliteRepo struct {
	db *sql.DB
}

func NewSqliteRepo(db *sql.DB) Repository {
	return &SqliteRepo{db}
}

func (r *SqliteRepo) GetByOriginDestinationAndDate(ctx context.Context, origin, destination int, date string) ([]*TripResponse, error) {
	stmt, err := r.db.PrepareContext(ctx, `
    SELECT 
      v.id_viaje,
      v.hora_embarque,
      v.id_terminal_embarque,
      te.ubicacion as ubicacion_embarque,
      v.hora_desembarque,
      v.id_terminal_desembarque,
      td.ubicacion as ubicacion_desembarque,
      v.id_servicio,
      s.nombre as nombre_servicio,
      v.id_bus,
      b.piso as piso_bus,
      v.asientos_disponibles,
      v.precio_viaje
    FROM Viaje v
    INNER JOIN Ruta r ON v.id_ruta = r.id_ruta
    INNER JOIN Ciudad co ON r.id_ciudad_origen = co.id_ciudad 
    INNER JOIN Ciudad cd ON r.id_ciudad_destino = cd.id_ciudad
    INNER JOIN Terminal te ON v.id_terminal_embarque = te.id_terminal 
    INNER JOIN Terminal td ON v.id_terminal_desembarque = td.id_terminal 
    INNER JOIN Servicio s ON v.id_servicio = s.id_servicio 
    INNER JOIN Bus b ON v.id_bus = b.id_bus 
    WHERE 
      co.id_ciudad = ? AND 
      cd.id_ciudad = ? AND
      v.fecha_salida = ?;
    `)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query(origin, destination, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	trips := []*TripResponse{}

	for rows.Next() {
		var trip TripResponse
		err = rows.Scan(
			&trip.TripID,
			&trip.Boarding.Time,
			&trip.Boarding.TerminalID,
			&trip.Boarding.Location,
			&trip.Disembarkation.Time,
			&trip.Disembarkation.TerminalID,
			&trip.Disembarkation.Location,
			&trip.Service.ServiceID,
			&trip.Service.Name,
			&trip.Bus.BusID,
			&trip.Bus.FloorNumbers,
			&trip.SeatsAvailable,
			&trip.Price,
		)
		if err != nil {
			return nil, err
		}
		trips = append(trips, &trip)
	}

	return trips, nil
}

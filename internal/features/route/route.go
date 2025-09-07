package route

type Route struct {
	RutaID            int     `json:"ruta_id"`
	CityOriginID      int     `json:"city_origin_id"`
	CityDestinationID int     `json:"city_destination_id"`
	Price             float32 `json:"price"`
}

package trip

type Trip struct {
	TripID                   int     `json:"trip_id"`
	RutaID                   int     `json:"ruta_id"`
	DepartureDate            string  `json:"departure_date"`
	BoardingTime             string  `json:"boarding_time"`
	BoardingTerminalID       int     `json:"boarding_terminal_id"`
	DisembarkationTime       string  `json:"disembarkation_time"`
	DisembarkationTerminalID int     `json:"disembarkation_terminal_id"`
	State                    string  `json:"state"`
	ServiceID                int     `json:"service_id"`
	BusID                    int     `json:"bus_id"`
	TripPrice                float32 `json:"trip_price"`
	SeatsAvailable           int     `json:"seats_available"`
}

type TripResponse struct {
	TripID         int         `json:"trip_id"`
	Boarding       Terminal    `json:"boarding"`
	Disembarkation Terminal    `json:"disembarkation"`
	Service        ServiceData `json:"service"`
	Bus            Bus         `json:"bus"`
	SeatsAvailable int         `json:"seats_available"`
	Price          float32     `json:"price"`
}

type Terminal struct {
	TerminalID int    `json:"terminal_id"`
	Time       string `json:"time"`
	Location   string `json:"location"`
}

type ServiceData struct {
	ServiceID int    `json:"service_id"`
	Name      string `json:"name"`
}

type Bus struct {
	BusID        int `json:"bus_id"`
	FloorNumbers int `json:"floor_numbers"`
}

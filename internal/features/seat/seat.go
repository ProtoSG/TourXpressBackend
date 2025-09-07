package seat

type Seat struct {
	SeatID       int     `json:"seat_id"`
	BusID        int     `json:"bus_id"`
	SeatNumber   int     `json:"seat_number"`
	Floor        int     `json:"floor"`
	Price        float32 `json:"price"`
	Availability int     `json:"availability"`
}

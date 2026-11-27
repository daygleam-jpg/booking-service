package http

// Данные, которые клиент отправляет для создания бронирования.
type CreateBookingRequest struct {
	HotelID  int    `json:"hotel_id"`
	RoomID   int    `json:"room_id"`
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
}

// Ответ сервера после успешного создания бронирования.
type CreateBookingResponse struct {
	ID      int64  `json:"id"`
	Message string `json:"message"`
}

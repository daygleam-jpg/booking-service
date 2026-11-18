package http

import "net/http"

func NewRouter(
	hotelHandler *HotelHandler,
	roomHandler *RoomHandler,
	bookingHandler *BookingHandler,
	userHandler *UserHandler,
	adminUserHandler *AdminUserHandler,
	auth *AuthMiddleware,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Публичные маршруты авторизации
	mux.HandleFunc("POST /auth/register", userHandler.Register)
	mux.HandleFunc("POST /auth/login", userHandler.Login)

	// Публичный просмотр отелей и номеров
	mux.HandleFunc("GET /hotels", hotelHandler.GetAll)
	mux.HandleFunc("GET /hotels/{id}", hotelHandler.GetByID)
	mux.HandleFunc("GET /hotels/{id}/rooms", roomHandler.GetByHotelID)

	// Управление отелями — только admin
	mux.Handle(
		"POST /hotels",
		auth.RequireAuth(
			auth.RequireAdmin(
				http.HandlerFunc(hotelHandler.Create),
			),
		),
	)

	mux.Handle(
		"PUT /hotels/{id}",
		auth.RequireAuth(
			auth.RequireAdmin(
				http.HandlerFunc(hotelHandler.Update),
			),
		),
	)

	mux.Handle(
		"DELETE /hotels/{id}",
		auth.RequireAuth(
			auth.RequireAdmin(
				http.HandlerFunc(hotelHandler.Delete),
			),
		),
	)

	// Добавление номеров — только admin
	mux.Handle(
		"POST /hotels/{id}/rooms",
		auth.RequireAuth(
			auth.RequireAdmin(
				http.HandlerFunc(roomHandler.Create),
			),
		),
	)

	// Бронирования — только авторизованные пользователи
	mux.Handle(
		"POST /bookings",
		auth.RequireAuth(
			http.HandlerFunc(bookingHandler.Create),
		),
	)

	mux.Handle(
		"DELETE /bookings/{id}",
		auth.RequireAuth(
			http.HandlerFunc(bookingHandler.Cancel),
		),
	)

	// Просмотр пользователей — только admin
	mux.Handle(
		"GET /admin/users",
		auth.RequireAuth(
			auth.RequireAdmin(
				http.HandlerFunc(adminUserHandler.ListUsers),
			),
		),
	)

	// Блокировка и разблокировка пользователей — только admin
	mux.Handle(
		"PATCH /admin/users/{id}/active",
		auth.RequireAuth(
			auth.RequireAdmin(
				http.HandlerFunc(adminUserHandler.SetActive),
			),
		),
	)

	return mux
}

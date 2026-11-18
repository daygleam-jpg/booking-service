package http

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"applicationDesignTest/internal/usecase"
)

type bookingUseCase interface {
	CreateBooking(input usecase.CreateBookingInput) (int64, error)
	CancelBooking(bookingID int, userID int) error
}

type BookingHandler struct {
	bookingUC bookingUseCase
}

func NewBookingHandler(uc bookingUseCase) *BookingHandler {
	return &BookingHandler{
		bookingUC: uc,
	}
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Получаем ID пользователя из проверенного JWT.
	userID, ok := UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userIDInt := int(userID)
	if int64(userIDInt) != userID {
		http.Error(w, "Invalid user ID", http.StatusUnauthorized)
		return
	}

	// Читаем данные бронирования без user_id.
	var request CreateBookingRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Запрещаем дополнительные данные после JSON.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	input := usecase.CreateBookingInput{
		UserID:  userIDInt,
		HotelID: request.HotelID,
		RoomID:  request.RoomID,
	}

	var err error

	input.CheckIn, err = time.Parse("2006-01-02", request.CheckIn)
	if err != nil {
		http.Error(w, "Invalid check_in date", http.StatusBadRequest)
		return
	}

	input.CheckOut, err = time.Parse("2006-01-02", request.CheckOut)
	if err != nil {
		http.Error(w, "Invalid check_out date", http.StatusBadRequest)
		return
	}

	bookingID, err := h.bookingUC.CreateBooking(input)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			http.Error(w, "Room not found", http.StatusNotFound)

		case err.Error() == "room does not belong to the specified hotel",
			err.Error() == "invalid booking identifiers",
			err.Error() == "departure date must be after arrival date",
			err.Error() == "arrival date cannot be in the past":
			http.Error(w, err.Error(), http.StatusBadRequest)

		case err.Error() == "room is under maintenance",
			err.Error() == "room is not available":
			http.Error(w, err.Error(), http.StatusConflict)

		default:
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(CreateBookingResponse{
		ID:      bookingID,
		Message: "Booking created successfully",
	})
}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	// Получаем ID пользователя из проверенного JWT.
	userID, ok := UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userIDInt := int(userID)
	if int64(userIDInt) != userID {
		http.Error(w, "Invalid user ID", http.StatusUnauthorized)
		return
	}

	bookingID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || bookingID <= 0 {
		http.Error(w, "Invalid booking ID", http.StatusBadRequest)
		return
	}

	// Отменяем бронирование только его владельца.
	err = h.bookingUC.CancelBooking(bookingID, userIDInt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Booking not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

package booking

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/stiffjobs/cinemas/internal/utils"
)

type handler struct {
	svc *Service
}

func NewHandler(svc *Service) *handler {
	return &handler{svc}
}

func (h *handler) HoldSeat(w http.ResponseWriter, r *http.Request) {
	movieID := r.PathValue("movieID")
	seatID := r.PathValue("seatID")

	type holdRequest struct {
		UserID string `json:"user_id"`
	}

	var req holdRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	data := Booking{
		MovieID: movieID,
		SeatID:  seatID,
		UserID:  req.UserID,
	}

	session, err := h.svc.Book(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type holdResponse struct {
		SessionID string    `json:"session_id"`
		MovieID   string    `json:"movie_id"`
		SeatID    string    `json:"seat_id"`
		ExpiresAt time.Time `json:"expires_at"`
	}

	utils.WriteJSON(w, http.StatusCreated, holdResponse{
		SessionID: session.ID,
		MovieID:   movieID,
		SeatID:    seatID,
		ExpiresAt: session.ExpiresAt,
	})
}

func (h *handler) ConfirmSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionID")

	type confirmRequest struct {
		UserID string `json:"user_id"`
	}

	var req confirmRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := h.svc.ConfirmBooking(sessionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type confirmResponse struct {
		SessionID string `json:"session_id"`
		Status    string `json:"status"`
	}
	utils.WriteJSON(w, http.StatusCreated, confirmResponse{
		SessionID: sessionID,
		Status:    "confirmed",
	})
}

func (h *handler) CancelSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionID")

	type cancelRequest struct {
		UserID string `json:"user_id"`
	}

	var req cancelRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err := h.svc.CancelBooking(sessionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	type cancelResponse struct {
		SessionID string `json:"session_id"`
		Status    string `json:"status"`
	}

	utils.WriteJSON(w, http.StatusNoContent, cancelResponse{
		SessionID: sessionID,
		Status:    "canceled",
	})
}

func (h *handler) ListSeats(w http.ResponseWriter, r *http.Request) {
	movieID := r.PathValue("movieID")
	bookings := h.svc.ListBookings(movieID)

	seats := make([]seatInfo, 0, len(bookings))
	for _, booking := range bookings {
		seats = append(seats, seatInfo{
			SeatID:    booking.SeatID,
			UserID:    booking.UserID,
			Booked:    true,
			Confirmed: booking.Status == "confirmed",
		})
	}

	utils.WriteJSON(w, http.StatusOK, seats)
}

type seatInfo struct {
	SeatID    string `json:"seat_id"`
	Booked    bool   `json:"booked"`
	UserID    string `json:"user_id"`
	Confirmed bool   `json:"confirmed"`
}

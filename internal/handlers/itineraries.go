package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"ibuddy/internal/itineraries"
	"ibuddy/internal/middleware"
	"ibuddy/internal/users"
)

// itineraryService is the slice of *itineraries.Service that these handlers
// need.
type itineraryService interface {
	Create(ctx context.Context, in itineraries.CreateItineraryInput) (*itineraries.Itinerary, error)
	Get(ctx context.Context, id int64) (*itineraries.Itinerary, error)
	ListByCity(ctx context.Context, city string) ([]itineraries.Itinerary, error)
}

type stopRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type createItineraryRequest struct {
	Title       string        `json:"title"`
	Description string        `json:"description"`
	City        string        `json:"city"`
	IsPublished bool          `json:"is_published"`
	Stops       []stopRequest `json:"stops"`
}

type stopResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	OrderIndex  int    `json:"order_index"`
}

type itineraryResponse struct {
	ID          int64          `json:"id"`
	LocalID     int64          `json:"local_id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	City        string         `json:"city"`
	IsPublished bool           `json:"is_published"`
	Stops       []stopResponse `json:"stops,omitempty"`
}

func CreateItinerary(svc itineraryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := middleware.ClaimsFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if claims.Role != string(users.RoleLocal) {
			writeError(w, http.StatusForbidden, "only locals can create itineraries")
			return
		}

		var req createItineraryRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		stops := make([]itineraries.StopInput, len(req.Stops))
		for i, s := range req.Stops {
			stops[i] = itineraries.StopInput{Name: s.Name, Description: s.Description}
		}

		it, err := svc.Create(r.Context(), itineraries.CreateItineraryInput{
			LocalID:     claims.UserID,
			Title:       req.Title,
			Description: req.Description,
			City:        req.City,
			IsPublished: req.IsPublished,
			Stops:       stops,
		})
		if err != nil {
			if errors.Is(err, itineraries.ErrInvalidInput) {
				writeError(w, http.StatusBadRequest, "title and city are required")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not create itinerary")
			return
		}

		writeJSON(w, http.StatusCreated, toItineraryResponse(it))
	}
}

func GetItinerary(svc itineraryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid itinerary id")
			return
		}

		it, err := svc.Get(r.Context(), id)
		if err != nil {
			if errors.Is(err, itineraries.ErrNotFound) {
				writeError(w, http.StatusNotFound, "itinerary not found")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not fetch itinerary")
			return
		}

		writeJSON(w, http.StatusOK, toItineraryResponse(it))
	}
}

func ListItineraries(svc itineraryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		city := r.URL.Query().Get("city")
		if city == "" {
			writeError(w, http.StatusBadRequest, "city query parameter is required")
			return
		}

		list, err := svc.ListByCity(r.Context(), city)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not list itineraries")
			return
		}

		resp := make([]itineraryResponse, len(list))
		for i, it := range list {
			resp[i] = toItineraryResponse(&it)
		}

		writeJSON(w, http.StatusOK, resp)
	}
}

func toItineraryResponse(it *itineraries.Itinerary) itineraryResponse {
	stops := make([]stopResponse, len(it.Stops))
	for i, s := range it.Stops {
		stops[i] = stopResponse{ID: s.ID, Name: s.Name, Description: s.Description, OrderIndex: s.OrderIndex}
	}
	return itineraryResponse{
		ID:          it.ID,
		LocalID:     it.LocalID,
		Title:       it.Title,
		Description: it.Description,
		City:        it.City,
		IsPublished: it.IsPublished,
		Stops:       stops,
	}
}

package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"clinicapi/dto"
	"clinicapi/services"
)

type AppointmentHandler struct {
	Service *services.AppointmentService
}

func NewAppointmentHandler(s *services.AppointmentService) *AppointmentHandler {
	return &AppointmentHandler{Service: s}
}

func (h *AppointmentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetAll(w, r)
	case http.MethodPost:
		h.Create(w, r)
	case http.MethodPut:
		h.Update(w, r)
	case http.MethodDelete:
		h.Delete(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *AppointmentHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var filter services.AppointmentFilter

	if doctorIDStr := q.Get("doctor_id"); doctorIDStr != "" {
		if id, err := strconv.ParseInt(doctorIDStr, 10, 64); err == nil {
			filter.DoctorID = &id
		}
	}

	if customerIDStr := q.Get("customer_id"); customerIDStr != "" {
		if id, err := strconv.ParseInt(customerIDStr, 10, 64); err == nil {
			filter.CustomerID = &id
		}
	}

	if date := q.Get("date"); date != "" {
		filter.Date = &date
	}

	if pageStr := q.Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			filter.Page = p
		}
	}

	if pageSizeStr := q.Get("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil {
			filter.PageSize = ps
		}
	}

	appointments, err := h.Service.GetAllFiltered(filter)
	if err != nil {
		http.Error(w, "error fetching appointments", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(appointments)
}

func (h *AppointmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body dto.CreateAppointmentDTO
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	appointment, err := h.Service.Create(body)
	if err != nil {
		http.Error(w, "failed to create", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(appointment)
}

func (h *AppointmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var body dto.UpdateAppointmentDTO
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := h.Service.Update(id, body); err != nil {
		http.Error(w, "failed to update", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *AppointmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.Service.Delete(id); err != nil {
		http.Error(w, "failed to delete", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

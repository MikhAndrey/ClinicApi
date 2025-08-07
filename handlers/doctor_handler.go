package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"clinicapi/dto"
	"clinicapi/services"
)

type DoctorHandler struct {
	Service *services.DoctorService
}

func NewDoctorHandler(s *services.DoctorService) *DoctorHandler {
	return &DoctorHandler{Service: s}
}

func (h *DoctorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

func (h *DoctorHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	doctors, err := h.Service.GetAll()
	if err != nil {
		http.Error(w, "error fetching doctors", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(doctors)
}

func (h *DoctorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body dto.CreateDoctorDTO
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	doctor, err := h.Service.Create(body)
	if err != nil {
		http.Error(w, "failed to create", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(doctor)
}

func (h *DoctorHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var body dto.UpdateDoctorDTO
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

func (h *DoctorHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

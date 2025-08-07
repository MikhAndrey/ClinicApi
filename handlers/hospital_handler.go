package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"clinicapi/dto"
	"clinicapi/services"
)

type HospitalHandler struct {
	Service *services.HospitalService
}

func NewHospitalHandler(s *services.HospitalService) *HospitalHandler {
	return &HospitalHandler{Service: s}
}

func (h *HospitalHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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

func (h *HospitalHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	hospitals, err := h.Service.GetAll()
	if err != nil {
		http.Error(w, "error fetching hospitals", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(hospitals)
}

func (h *HospitalHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body dto.CreateHospitalDTO
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	hospital, err := h.Service.Create(body)
	if err != nil {
		http.Error(w, "failed to create", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(hospital)
}

func (h *HospitalHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var body dto.UpdateHospitalDTO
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

func (h *HospitalHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

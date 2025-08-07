package handlers

import (
	"clinicapi/services"
)

type Handler struct {
	CustomerHandler    *CustomerHandler
	DoctorHandler      *DoctorHandler
	HospitalHandler    *HospitalHandler
	AppointmentHandler *AppointmentHandler
	RefreshHandler     *RefreshHandler
	LoginHandler       *LoginHandler
}

func NewHandler(s *services.Services) *Handler {
	return &Handler{
		CustomerHandler:    NewCustomerHandler(s.Customer),
		DoctorHandler:      NewDoctorHandler(s.Doctor),
		HospitalHandler:    NewHospitalHandler(s.Hospital),
		AppointmentHandler: NewAppointmentHandler(s.Appointment),
		LoginHandler:       NewLoginHandler(s.Auth),
		RefreshHandler:     NewRefreshHandler(s.Auth),
	}
}

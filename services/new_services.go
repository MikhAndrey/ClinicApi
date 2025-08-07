package services

import "clinicapi/repositories"

type Services struct {
	Customer    *CustomerService
	Doctor      *DoctorService
	Hospital    *HospitalService
	Appointment *AppointmentService
	Auth        *AuthService
}

func NewServices(r *repositories.Repositories) *Services {
	return &Services{
		Customer:    NewCustomerService(r.Customer),
		Doctor:      NewDoctorService(r.Doctor),
		Hospital:    NewHospitalService(r.Hospital),
		Appointment: NewAppointmentService(r.Appointment),
		Auth:        NewAuthService(r.User, r.Token),
	}
}

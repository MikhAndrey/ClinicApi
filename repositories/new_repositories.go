package repositories

import (
	"clinicapi/auth"

	"github.com/jmoiron/sqlx"
)

type Repositories struct {
	Customer    *CustomerRepository
	Doctor      *DoctorRepository
	Hospital    *HospitalRepository
	Appointment *AppointmentRepository
	User        *UserRepository
	Token       *auth.TokenStore
}

func NewRepositories(db *sqlx.DB) *Repositories {
	return &Repositories{
		Customer:    NewCustomerRepository(db),
		Doctor:      NewDoctorRepository(db),
		Hospital:    NewHospitalRepository(db),
		Appointment: NewAppointmentRepository(db),
		User:        NewUserRepository(db),
		Token:       auth.NewTokenStore(),
	}
}

package models

type Doctor struct {
	ID           int64         `db:"id" json:"id"`
	FullName     string        `db:"fullname" json:"fullname"`
	Email        string        `db:"email" json:"email"`
	Phone        string        `db:"phone" json:"phone"`
	Address      string        `db:"address" json:"address"`
	HospitalID   int64         `db:"hospital_id" json:"hospital_id"`
	Appointments []Appointment `json:"appointments,omitempty"`
}

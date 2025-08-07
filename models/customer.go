package models

type Customer struct {
	ID           int64         `db:"id" json:"id"`
	FullName     string        `db:"fullname" json:"fullname"`
	Email        string        `db:"email" json:"email"`
	Phone        string        `db:"phone" json:"phone"`
	Address      string        `db:"address" json:"address"`
	Appointments []Appointment `json:"appointments,omitempty"`
}

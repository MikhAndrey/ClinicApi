package models

type Appointment struct {
	ID         int64  `db:"id" json:"id"`
	Date       string `db:"date" json:"date"`
	StartTime  string `db:"start" json:"start_time"`
	EndTime    string `db:"end" json:"end_time"`
	DoctorID   int64  `db:"doctor_id" json:"doctor_id"`
	CustomerID int64  `db:"customer_id" json:"customer_id"`

	Doctor   *Doctor   `json:"doctor,omitempty"`
	Customer *Customer `json:"customer,omitempty"`
}

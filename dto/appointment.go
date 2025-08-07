package dto

type CreateAppointmentDTO struct {
	Date       string `json:"date"`
	Start      string `json:"start"`
	End        string `json:"end"`
	DoctorID   int64  `json:"doctor_id"`
	CustomerID int64  `json:"customer_id"`
}

type UpdateAppointmentDTO struct {
	Date       *string `json:"date,omitempty"`
	Start      *string `json:"start,omitempty"`
	End        *string `json:"end,omitempty"`
	DoctorID   *int64  `json:"doctor_id,omitempty"`
	CustomerID *int64  `json:"customer_id,omitempty"`
}

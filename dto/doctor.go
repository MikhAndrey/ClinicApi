package dto

type CreateDoctorDTO struct {
	FullName   string `json:"fullname"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
	HospitalID int64  `json:"hospital_id"`
}

type UpdateDoctorDTO struct {
	FullName   *string `json:"fullname,omitempty"`
	Email      *string `json:"email,omitempty"`
	Phone      *string `json:"phone,omitempty"`
	Address    *string `json:"address,omitempty"`
	HospitalID *int64  `json:"hospital_id,omitempty"`
}

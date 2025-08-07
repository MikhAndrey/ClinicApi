package dto

type CreateHospitalDTO struct {
	FullName string `json:"fullname"`
	Address  string `json:"address"`
}

type UpdateHospitalDTO struct {
	FullName *string `json:"fullname,omitempty"`
	Address  *string `json:"address,omitempty"`
}

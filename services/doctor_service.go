package services

import (
	"clinicapi/dto"
	"clinicapi/models"
	"clinicapi/repositories"
)

type DoctorService struct {
	Repo *repositories.DoctorRepository
}

func NewDoctorService(r *repositories.DoctorRepository) *DoctorService {
	return &DoctorService{Repo: r}
}

func (s *DoctorService) GetAll() ([]models.Doctor, error) {
	return s.Repo.GetAll()
}

func (s *DoctorService) GetByID(id int64) (*models.Doctor, error) {
	return s.Repo.GetByID(id)
}

func (s *DoctorService) Create(dto dto.CreateDoctorDTO) (*models.Doctor, error) {
	doc := &models.Doctor{
		FullName:   dto.FullName,
		Email:      dto.Email,
		Phone:      dto.Phone,
		Address:    dto.Address,
		HospitalID: dto.HospitalID,
	}
	err := s.Repo.Create(doc)
	return doc, err
}

func (s *DoctorService) Update(id int64, dto dto.UpdateDoctorDTO) error {
	current, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}
	if dto.FullName != nil {
		current.FullName = *dto.FullName
	}
	if dto.Email != nil {
		current.Email = *dto.Email
	}
	if dto.Phone != nil {
		current.Phone = *dto.Phone
	}
	if dto.Address != nil {
		current.Address = *dto.Address
	}
	if dto.HospitalID != nil {
		current.HospitalID = *dto.HospitalID
	}
	return s.Repo.Update(id, current)
}

func (s *DoctorService) Delete(id int64) error {
	return s.Repo.Delete(id)
}

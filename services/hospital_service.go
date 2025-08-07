package services

import (
	"clinicapi/dto"
	"clinicapi/models"
	"clinicapi/repositories"
)

type HospitalService struct {
	Repo *repositories.HospitalRepository
}

func NewHospitalService(repo *repositories.HospitalRepository) *HospitalService {
	return &HospitalService{Repo: repo}
}

func (s *HospitalService) GetAll() ([]models.Hospital, error) {
	return s.Repo.GetAll()
}

func (s *HospitalService) GetByID(id int64) (*models.Hospital, error) {
	return s.Repo.GetByID(id)
}

func (s *HospitalService) Create(dto dto.CreateHospitalDTO) (*models.Hospital, error) {
	h := &models.Hospital{
		Name:    dto.FullName,
		Address: dto.Address,
	}
	err := s.Repo.Create(h)
	return h, err
}

func (s *HospitalService) Update(id int64, dto dto.UpdateHospitalDTO) error {
	current, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}
	if dto.FullName != nil {
		current.Name = *dto.FullName
	}
	if dto.Address != nil {
		current.Address = *dto.Address
	}
	return s.Repo.Update(id, current)
}

func (s *HospitalService) Delete(id int64) error {
	return s.Repo.Delete(id)
}

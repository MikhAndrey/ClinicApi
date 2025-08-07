package services

import (
	"clinicapi/dto"
	"clinicapi/models"
	"clinicapi/repositories"
)

type CustomerService struct {
	Repo *repositories.CustomerRepository
}

func NewCustomerService(repo *repositories.CustomerRepository) *CustomerService {
	return &CustomerService{Repo: repo}
}

func (s *CustomerService) GetAll() ([]models.Customer, error) {
	return s.Repo.GetAll()
}

func (s *CustomerService) GetByID(id int64) (*models.Customer, error) {
	return s.Repo.GetByID(id)
}

func (s *CustomerService) Create(dto dto.CreateCustomerDTO) (*models.Customer, error) {
	customer := &models.Customer{
		FullName: dto.FullName,
		Email:    dto.Email,
		Phone:    dto.Phone,
		Address:  dto.Address,
	}
	err := s.Repo.Create(customer)
	return customer, err
}

func (s *CustomerService) Update(id int64, dto dto.UpdateCustomerDTO) error {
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
	return s.Repo.Update(id, current)
}

func (s *CustomerService) Delete(id int64) error {
	return s.Repo.Delete(id)
}

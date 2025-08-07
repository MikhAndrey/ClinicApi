package services

import (
	"clinicapi/dto"
	"clinicapi/models"
	"clinicapi/repositories"
)

type AppointmentService struct {
	Repo *repositories.AppointmentRepository
}

type AppointmentFilter struct {
	DoctorID   *int64
	CustomerID *int64
	Date       *string
	Page       int
	PageSize   int
}

func NewAppointmentService(r *repositories.AppointmentRepository) *AppointmentService {
	return &AppointmentService{Repo: r}
}

func (s *AppointmentService) GetAll() ([]models.Appointment, error) {
	return s.Repo.GetAll()
}

func (s *AppointmentService) GetAllFiltered(filter AppointmentFilter) ([]models.Appointment, error) {
	f := repositories.FilterParams{
		DoctorID:   filter.DoctorID,
		CustomerID: filter.CustomerID,
		Date:       filter.Date,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
	}
	return s.Repo.GetAllWithRelationsAndFilter(f)
}

func (s *AppointmentService) GetByID(id int64) (*models.Appointment, error) {
	return s.Repo.GetByID(id)
}

func (s *AppointmentService) Create(dto dto.CreateAppointmentDTO) (*models.Appointment, error) {
	a := &models.Appointment{
		Date:       dto.Date,
		StartTime:  dto.Start,
		EndTime:    dto.End,
		DoctorID:   dto.DoctorID,
		CustomerID: dto.CustomerID,
	}
	err := s.Repo.Create(a)
	return a, err
}

func (s *AppointmentService) Update(id int64, dto dto.UpdateAppointmentDTO) error {
	current, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}
	if dto.Date != nil {
		current.Date = *dto.Date
	}
	if dto.Start != nil {
		current.StartTime = *dto.Start
	}
	if dto.End != nil {
		current.EndTime = *dto.End
	}
	if dto.DoctorID != nil {
		current.DoctorID = *dto.DoctorID
	}
	if dto.CustomerID != nil {
		current.CustomerID = *dto.CustomerID
	}
	return s.Repo.Update(id, current)
}

func (s *AppointmentService) Delete(id int64) error {
	return s.Repo.Delete(id)
}

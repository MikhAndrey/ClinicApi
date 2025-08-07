package repositories

import (
	"clinicapi/models"

	"github.com/jmoiron/sqlx"
)

type HospitalRepository struct {
	DB *sqlx.DB
}

func NewHospitalRepository(db *sqlx.DB) *HospitalRepository {
	return &HospitalRepository{DB: db}
}

func (r *HospitalRepository) GetAll() ([]models.Hospital, error) {
	var hospitals []models.Hospital
	err := r.DB.Select(&hospitals, "SELECT * FROM hospitals")
	return hospitals, err
}

func (r *HospitalRepository) GetByID(id int64) (*models.Hospital, error) {
	var h models.Hospital
	err := r.DB.Get(&h, "SELECT * FROM hospitals WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func (r *HospitalRepository) Create(h *models.Hospital) error {
	return r.DB.QueryRowx(
		`INSERT INTO hospitals (fullname, address) VALUES ($1, $2) RETURNING id`,
		h.Name, h.Address,
	).Scan(&h.ID)
}

func (r *HospitalRepository) Update(id int64, h *models.Hospital) error {
	_, err := r.DB.Exec(
		`UPDATE hospitals SET fullname = $1, address = $2 WHERE id = $3`,
		h.Name, h.Address, id,
	)
	return err
}

func (r *HospitalRepository) Delete(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM hospitals WHERE id = $1`, id)
	return err
}

package repositories

import (
	"clinicapi/models"

	"github.com/jmoiron/sqlx"
)

type DoctorRepository struct {
	DB *sqlx.DB
}

func NewDoctorRepository(db *sqlx.DB) *DoctorRepository {
	return &DoctorRepository{DB: db}
}

func (r *DoctorRepository) GetAll() ([]models.Doctor, error) {
	var doctors []models.Doctor
	err := r.DB.Select(&doctors, "SELECT * FROM doctors")
	return doctors, err
}

func (r *DoctorRepository) GetByID(id int64) (*models.Doctor, error) {
	var d models.Doctor
	err := r.DB.Get(&d, "SELECT * FROM doctors WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DoctorRepository) Create(d *models.Doctor) error {
	return r.DB.QueryRowx(`
		INSERT INTO doctors (fullname, email, phone, address, hospital_id)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, d.FullName, d.Email, d.Phone, d.Address, d.HospitalID).Scan(&d.ID)
}

func (r *DoctorRepository) Update(id int64, d *models.Doctor) error {
	_, err := r.DB.Exec(`
		UPDATE doctors SET fullname=$1, email=$2, phone=$3, address=$4, hospital_id=$5
		WHERE id = $6
	`, d.FullName, d.Email, d.Phone, d.Address, d.HospitalID, id)
	return err
}

func (r *DoctorRepository) Delete(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM doctors WHERE id = $1`, id)
	return err
}

package repositories

import (
	"clinicapi/models"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type AppointmentRepository struct {
	DB *sqlx.DB
}

type FilterParams struct {
	DoctorID   *int64
	CustomerID *int64
	Date       *string
	Page       int
	PageSize   int
}

func NewAppointmentRepository(db *sqlx.DB) *AppointmentRepository {
	return &AppointmentRepository{DB: db}
}

func (r *AppointmentRepository) GetAll() ([]models.Appointment, error) {
	var appointments []models.Appointment
	err := r.DB.Select(&appointments, "SELECT * FROM appointments")
	return appointments, err
}

func (r *AppointmentRepository) GetByID(id int64) (*models.Appointment, error) {
	var a models.Appointment
	err := r.DB.Get(&a, "SELECT * FROM appointments WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AppointmentRepository) GetAllWithRelationsAndFilter(f FilterParams) ([]models.Appointment, error) {
	query := `
	SELECT
		a.id, a.date, a.start, a.end, a.doctor_id, a.customer_id,
		d.id "doctor.id", d.fullname "doctor.fullname", d.email "doctor.email", d.phone "doctor.phone", d.address "doctor.address", d.hospital_id "doctor.hospital_id",
		c.id "customer.id", c.fullname "customer.fullname", c.email "customer.email", c.phone "customer.phone", c.address "customer.address"
	FROM appointments a
	LEFT JOIN doctors d ON a.doctor_id = d.id
	LEFT JOIN customers c ON a.customer_id = c.id
	`

	var conditions []string
	var args []interface{}

	if f.DoctorID != nil {
		conditions = append(conditions, "a.doctor_id = ?")
		args = append(args, *f.DoctorID)
	}
	if f.CustomerID != nil {
		conditions = append(conditions, "a.customer_id = ?")
		args = append(args, *f.CustomerID)
	}
	if f.Date != nil {
		conditions = append(conditions, "a.date = ?")
		args = append(args, *f.Date)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY a.date DESC, a.start ASC"

	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 {
		f.PageSize = 10
	}

	offset := (f.Page - 1) * f.PageSize
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", f.PageSize, offset)

	var appointments []models.Appointment

	query = r.DB.Rebind(query)
	err := r.DB.Select(&appointments, query, args...)
	return appointments, err
}

func (r *AppointmentRepository) Create(a *models.Appointment) error {
	return r.DB.QueryRowx(`
		INSERT INTO appointments (date, start, end, doctor_id, customer_id)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`, a.Date, a.StartTime, a.EndTime, a.DoctorID, a.CustomerID).Scan(&a.ID)
}

func (r *AppointmentRepository) Update(id int64, a *models.Appointment) error {
	_, err := r.DB.Exec(`
		UPDATE appointments SET date=$1, start=$2, end=$3, doctor_id=$4, customer_id=$5 WHERE id=$6
	`, a.Date, a.StartTime, a.EndTime, a.DoctorID, a.CustomerID, id)
	return err
}

func (r *AppointmentRepository) Delete(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM appointments WHERE id=$1`, id)
	return err
}

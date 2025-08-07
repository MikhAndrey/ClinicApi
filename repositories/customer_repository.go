package repositories

import (
	"clinicapi/models"

	"github.com/jmoiron/sqlx"
)

type CustomerRepository struct {
	DB *sqlx.DB
}

func NewCustomerRepository(db *sqlx.DB) *CustomerRepository {
	return &CustomerRepository{DB: db}
}

func (r *CustomerRepository) GetAll() ([]models.Customer, error) {
	var customers []models.Customer
	err := r.DB.Select(&customers, "SELECT * FROM customers")
	return customers, err
}

func (r *CustomerRepository) GetByID(id int64) (*models.Customer, error) {
	var customer models.Customer
	err := r.DB.Get(&customer, "SELECT * FROM customers WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *CustomerRepository) Create(c *models.Customer) error {
	return r.DB.QueryRowx(
		`INSERT INTO customers (fullname, email, phone, address)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		c.FullName, c.Email, c.Phone, c.Address,
	).Scan(&c.ID)
}

func (r *CustomerRepository) Update(id int64, c *models.Customer) error {
	_, err := r.DB.Exec(
		`UPDATE customers SET fullname = $1, email = $2, phone = $3, address = $4 WHERE id = $5`,
		c.FullName, c.Email, c.Phone, c.Address, id,
	)
	return err
}

func (r *CustomerRepository) Delete(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM customers WHERE id = $1`, id)
	return err
}

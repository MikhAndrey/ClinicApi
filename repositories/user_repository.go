package repositories

import (
	"clinicapi/models"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	DB *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.DB.Get(&user, "SELECT * FROM users WHERE username = $1", username)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindNameByUserId(id int64) (*string, error) {
	var username string
	err := r.DB.Get(&username, "SELECT username FROM users WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &username, nil
}

func (r *UserRepository) FindWithRoles(username string) (*models.User, error) {
	var user models.User
	err := r.DB.Get(&user, "SELECT * FROM users WHERE username = $1", username)
	if err != nil {
		return nil, err
	}

	var roles []models.Role
	err = r.DB.Select(&roles, `
		SELECT roles.id, roles.name
		FROM roles
		JOIN user_roles ur ON roles.id = ur.role_id
		WHERE ur.user_id = $1
	`, user.ID)
	if err != nil {
		return nil, err
	}

	for i := range roles {
		var permissions []models.Permission
		err := r.DB.Select(&permissions, `
			SELECT p.id, p.name
			FROM permissions p
			JOIN role_permissions rp ON rp.permission_id = p.id
			WHERE rp.role_id = $1
		`, roles[i].ID)
		if err != nil {
			return nil, err
		}
		roles[i].Permissions = permissions
	}
	user.Roles = roles

	return &user, nil
}

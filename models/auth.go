package models

type User struct {
	ID       int64  `db:"id" json:"id"`
	Username string `db:"username" json:"username"`
	Password string `db:"password_hash" json:"-"`
	Roles    []Role `json:"roles,omitempty"`
}

type Role struct {
	ID          int64        `db:"id" json:"id"`
	Name        string       `db:"name" json:"name"`
	Permissions []Permission `json:"permissions,omitempty"`
}

type Permission struct {
	ID   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

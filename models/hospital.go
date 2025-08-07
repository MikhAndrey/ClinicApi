package models

type Hospital struct {
	ID      int64    `db:"id" json:"id"`
	Name    string   `db:"fullname" json:"fullname"`
	Address string   `db:"address" json:"address"`
	Doctors []Doctor `json:"doctors,omitempty"`
}

package models

import (
	"database/sql"
	"time"
)

type User struct {
	ID         string `json:"id"`
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	School_id  string `json:"school_id"`
	Role_id    string `json:"role_id"`
	Referal_id sql.NullString `json:"referal_id"`
	Created_at time.Time `json:"created_at"`
	Occupation string `json:"occupation"`
	Updated_at sql.NullTime `json:"updated_at"`
}

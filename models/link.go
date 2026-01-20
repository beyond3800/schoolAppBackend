package models

import (
	"database/sql"
	"time"
)

type Link struct {
	Id         string `json:"id"`
	School_id  string `json:"school_id"`
	Created_by string `json:"created_by"`
	Occupation string `json:"occupation"`
	Created_at time.Time `json:"created_at"`
	Expires_at sql.NullTime `json:"expires_at"`
}
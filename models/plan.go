package models

import (
	"database/sql"
	"time"
)

	type Plan struct {
		Id string `json:"id"`
		Name string `json:"name"`
		Amount int `json:"amount"`
		Duration string `json:"duration"`
		Created_by string `json:"created_by"`
		Plan_benefit string `json:"plan_benefit"`
		Created_at time.Time `json:"created_at"`
		Updated_at sql.NullTime `json:"updated_at"`
	}
			
package models

import "time"

type Role struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	Created_by string `json:"created_by"`
	Created_at time.Time `json:"created_at"`
}
package models

import "time"

type AudibleLog struct {
	Id         string `json:"id"`
	Route      string `json:"route"`
	Method     string `json:"method"`
	Status     string `json:"status"`
	Created_by string `json:"created_by"`
	Created_at time.Time `json:"created_at"`
}
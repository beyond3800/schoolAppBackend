package models

import "time"

// import "github.com/beyond3800/hawk/types"


type School struct {
	
	ID           string `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Email        string `json:"email"`
	City         string `json:"city"`
	Plan_id      string `json:"plan_id"`
	Address      string `json:"address"`
	Location     string `json:"location"`
	Admission_for string `json:"admission_for"`
	Created_by    string `json:"created_by"`
	Created_at    time.Time `json:"created_at"`
	Updated_at    time.Time `json:"updated_at"`
}

package types

import (
	"time"

	"github.com/beyond3800/hawk/models"
)

type SchoolType string

const (
	PublicSchool  SchoolType = "public"
	PrivateSchool SchoolType = "private"
)

type AddmissionType string

const (
	BoysOnly  AddmissionType = "boysOnly"
	GirlsOnly AddmissionType = "girlsOnly"
	All       AddmissionType = "all"
)

type Token struct {
	User_id string    `json:"user_id"`
	Jti     string    `json:"jti"`
	Exp     time.Time `json:"exp"`
}
type SchoolRegistration struct{
	School models.School `json:"school"`
	Admin models.User `json:"admin"`
}
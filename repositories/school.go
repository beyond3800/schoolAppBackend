package repositories

import (
	"context"
	"database/sql"
	"fmt"
	_ "time"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/models"
)


func GetSchool(ctx context.Context, schoolID string) (models.School, error){
	var school models.School
	query := `SELECT id, name, type, city, admission_for, plan_id, email, address, location, created_by, created_at, updated_at FROM schools WHERE id =?`
	err := db.DB.QueryRowContext(ctx,query,schoolID).Scan(
		&school.ID,
		&school.Name,
		&school.Type,
		&school.City,
		&school.Admission_for,
		&school.Plan_id,
		&school.Email,
		&school.Address,
		&school.Location,
		&school.Created_by,
		&school.Created_at,
		&school.Updated_at,
	)
	if err != nil{
		if err == sql.ErrNoRows{
			return school,fmt.Errorf("This school does not exist")
		}
		return school,fmt.Errorf("Unable to get this school or it does not exist")
	}
	return school, nil
}

func UpdateSchool(ctx context.Context,){}

func DeleteSchool(ctx context.Context,){}
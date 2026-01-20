package services

import (
	"context"

	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/repositories"
)

func GetSchool(ctx context.Context, schoolID string) (models.School, error){
	
	school,err := repositories.GetSchool(ctx,schoolID)
	if err != nil {
		return school, err
	}
	return school, nil

}
func UpdateSchool(ctx context.Context,){}

func DeleteSchool(ctx context.Context,){}
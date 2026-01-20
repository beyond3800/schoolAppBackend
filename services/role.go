package services

import (
	"context"
	"time"

	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/repositories"
)

func CreateRole(ctx context.Context, role models.Role, user models.User) error{
	ctx, cancel := context.WithTimeout(ctx, 5 *time.Second)
	defer cancel()
	err := repositories.CreateRole(ctx,role,user)
	if err != nil{
		return err
	}
	return nil
}
func GetRoles(ctx context.Context) ([]models.Role,error){
	ctx,cancel:= context.WithTimeout(ctx ,3*time.Second)

	defer cancel()
	roles,err:= repositories.GetRoles(ctx)
	if err !=nil{
		return roles,err
	}
	return roles,nil
}

func ShowRole(ctx context.Context, by string) (models.Role, error){
	ctx, cancel := context.WithTimeout(ctx,3*time.Second)
	defer cancel()
	role, err := repositories.ShowRole(ctx,by)
	if err != nil{
		return role, err
	}
	return role, nil
}
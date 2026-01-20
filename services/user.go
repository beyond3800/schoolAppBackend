package services

import (
	"context"
	"fmt"
	"time"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/repositories"
	"github.com/beyond3800/hawk/types"
)

func UserProfile(ctx context.Context, userId string) (models.User, error){
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	user,err := repositories.GetUser(ctx,userId)
	if err != nil{
		return user,err
	}
	return user,nil
}

func CreateUserWithLink(ctx context.Context, user models.User, role models.Role, link models.Link) error{
	tx,err:= db.DB.BeginTx(ctx,nil)
	if err !=nil{
		return fmt.Errorf("Unable to create user")
	}
	defer tx.Rollback()
	if err := repositories.CreateUser(tx, user, role, link); err != nil{
		return err
	}
	if err := repositories.UpdateReferalLink(tx, link.Id); err !=nil{
		return err
	}
	
	return tx.Commit()
}
func SchoolHasUsers(ctx context.Context, user models.User ) ([]models.User, error){
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	users,err := repositories.SchoolHasUsers(ctx,user)
	if err != nil{
		return users,err
	}
	return users,nil
}
func UpdateUser(ctx context.Context, user models.User) (models.User,error){
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	u,err := repositories.UpdateUser(ctx,user)
	if err != nil{
		return u,err
	}
	return u,nil
}
func DeleteUser(ctx context.Context, userID string) error{
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := repositories.DeleteUser(ctx, userID); err != nil{
		return err
	}
	return nil
	
}
func LogoutUser(ctx context.Context,tokenDetails types.Token) error{
	ctx,cancel := context.WithTimeout(ctx, 3* time.Second)
	defer cancel()
	if err := repositories.LogoutUser(ctx,tokenDetails); err != nil{
		return err
	}

	return nil
}
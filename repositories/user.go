package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/lib"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/types"
	"github.com/beyond3800/hawk/util"
)

func GetUser(ctx context.Context, user_id string) (models.User,error){
	var user models.User
	
	query := `SELECT id, school_id, firstName, lastName, email, occupation, role_id, referal_id, password, created_at, updated_at FROM users WHERE id=? OR email=?`
	if err := db.DB.QueryRowContext(ctx, query, user_id,user_id).Scan(&user.ID,
		&user.School_id,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.Occupation,
		&user.Role_id,
		&user.Referal_id,
		&user.Password,
		&user.Created_at,
		&user.Updated_at); err != nil{
			if err == sql.ErrNoRows {
				return user, fmt.Errorf("user not found")
			}
			fmt.Println(err)
		return user,err
	}
	return user, nil
}
func CreateUser(tx *sql.Tx, u models.User, role models.Role, link models.Link) error{
	query :=`INSERT INTO users(id, school_id, firstName, lastName, email, role_id, password, occupation, referal_id, created_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("Unable to Register user")
	}
	hashedPwd,err:= lib.HashPassword(u.Password)
	if err != nil{
		fmt.Println(err.Error())
		return fmt.Errorf("Unable to Register user")
	}
	
	id:= util.UniqueId("users")
	created_at := time.Now()
	_,err = stmt.Exec(id,link.School_id,u.FirstName,u.LastName, u.Email, role.Id, hashedPwd, link.Occupation, link.Created_by, created_at)
	if err != nil{
		if err := util.DulicatedKey(err); err {
			return fmt.Errorf("Email has been taken")
		}
		return fmt.Errorf("Unable to Register user")
	}
	defer stmt.Close()
	return nil
}

func SchoolHasUsers(ctx context.Context, user models.User) ([]models.User, error){
	var schoolUsers []models.User
	query := `SELECT id, school_id, firstName, lastName, email, occupation, role_id, referal_id, password, created_at, updated_at FROM users WHERE school_id=?`
	rows,err := db.DB.QueryContext(ctx, query, user.School_id)

	if err != nil{
		return schoolUsers, fmt.Errorf("Unable to fetch school users")
	}
	defer rows.Close()
	for rows.Next(){
		var user models.User
		err := rows.Scan(&user.ID,
			&user.School_id,
			&user.FirstName,
			&user.LastName,
			&user.Email,
			&user.Occupation,
			&user.Role_id,
			&user.Referal_id,
			&user.Password,
			&user.Created_at,
			&user.Updated_at); 
		if err != nil{
			if err == sql.ErrNoRows {
				return schoolUsers, fmt.Errorf("School users not found")
			}
		return schoolUsers,fmt.Errorf("School users not found")
		}
		schoolUsers = append(schoolUsers, user)
	}
	
	return schoolUsers, nil
}

func UpdateUser(ctx context.Context, u models.User) (models.User,error){
	stmt, err := db.DB.PrepareContext(ctx,"UPDATE users SET name=?, email=? WHERE id=?")
	if err != nil {
		return u,fmt.Errorf("Unable to update user")
	}
	_, err = stmt.ExecContext(ctx, u.FirstName, u.Email, u.ID)
	if err != nil {
		return u,fmt.Errorf("Unable to update user")
	}
	defer stmt.Close()
	return u,nil
}
func DeleteUser(ctx context.Context, userID string) error{
	stmt, err := db.DB.PrepareContext(ctx, "DELETE FROM users WHERE id=?")
	if err != nil {
		return fmt.Errorf("Unable to delete user")
	}
	_, err = stmt.ExecContext(ctx,userID)
	if err != nil {
		return fmt.Errorf("Unable to delete user")
	}
	return nil
}

func LogoutUser(ctx context.Context,tokenDetails types.Token) error{
	query := `INSERT INTO expired_tokens (id, jti, logout_at, expires_at) VALUE(?,?,?,?)`
	stmt,err := db.DB.PrepareContext(ctx, query)
	if err != nil{
		return fmt.Errorf("Unable to logout")
	}
	id := util.UniqueId("expired_tokens")
	logout_at := time.Now()

	if _,err := stmt.ExecContext(ctx, id,tokenDetails.Jti,logout_at,tokenDetails.Exp); err != nil{
		return fmt.Errorf("Unable to logout")
	}
	defer stmt.Close()
	return nil
}
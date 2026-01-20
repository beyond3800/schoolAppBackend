package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/util"
)

func CreateRole(ctx context.Context, role models.Role, user models.User) error {
	
	query := `INSERT INTO roles(id, name, created_at, created_by) VALUES (?,?,?,?)`
	stmt, err := db.DB.PrepareContext(ctx,query)
	if err != nil {
		return err
	}
	id := util.UniqueId("roles")
	created_at := time.Now()
	_, err = stmt.ExecContext(ctx, id, role.Name, created_at, user.ID)
	if err != nil {
		return err
	}
	defer stmt.Close()
	return nil
}

func GetRoles(ctx context.Context) ([]models.Role, error){
	var roles []models.Role
	query:= ` SELECT id, name, created_by, created_at FROM roles`

	rows,err:= db.DB.QueryContext(ctx,query)
	if err != nil{
		return roles, fmt.Errorf(`Unable to get all role`)
	}
	defer rows.Close()
	for rows.Next(){
		var r models.Role
		rows.Scan(&r.Id,&r.Name,&r.Created_by,&r.Created_at)
		roles = append(roles, r)
	}
	return roles,nil
}

func ShowRole(ctx context.Context, by string)(models.Role, error){
	var role models.Role
	roleQuery := `SELECT id, name, created_by, created_at FROM roles WHERE name =? OR id = ?`
	err := db.DB.QueryRowContext(ctx, roleQuery, by).Scan(&role.Id, &role.Name, &role.Created_by, &role.Created_at); 
	if err != nil{
		fmt.Println(err)
		return role, fmt.Errorf("Unable to get this role")
	}
	return  role, nil
}
package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/util"
)

func GetLink(ctx context.Context, link_id string) (models.Link, error){
var link models.Link

linkQuery := `SELECT school_id, created_by, occupation, expires_at FROM referal_links WHERE id =?`
err := db.DB.QueryRowContext(ctx, linkQuery, link_id).Scan(&link.School_id, &link.Created_by, &link.Occupation, &link.Expires_at)
if err != nil{
	return link, fmt.Errorf("Referal code is needed by the school before you can register")
}
return link, nil
}
func CreateLink(ctx context.Context, occupation string, user models.User) (string,error){
	id := util.UniqueId("referal_links")
	created_at:= time.Now()
	query := `INSERT INTO referal_links(id,school_id,created_by,created_at,occupation) VALUE(?,?,?,?,?)`
	stmt,err := db.DB.PrepareContext(ctx, query)
	if err != nil{
		fmt.Println(err)
		return "", fmt.Errorf("Unable to generate link")
	}
	if _,err := stmt.ExecContext(ctx, id,user.School_id,user.ID,created_at,occupation); err != nil{
		fmt.Println(err)
		return "", fmt.Errorf("Unable to generate link")
	}
	defer stmt.Close()
	return id, nil
}

func UpdateReferalLink(tx *sql.Tx, link_id string) error{
	stmt, err := tx.Prepare(`UPDATE referal_links set expires_at =? WHERE id =?`)
	if err != nil{
		return fmt.Errorf("An error occur while")
	}
	expire_now := time.Now()
	_,err = stmt.Exec(expire_now,link_id)
	if err != nil{
		return fmt.Errorf("An error occur while")
	}
	defer stmt.Close()
	return nil
}
func GetLinksByUserId(ctx context.Context,user models.User) ([]models.Link,  error){
	var links []models.Link
	query := `SELECT id,school_id,created_by,occupation,created_at,expires_at FROM referal_links WHERE created_by=?`
	rows,err:= db.DB.QueryContext(ctx, query, user.ID)
	if err != nil{
		fmt.Println(err)
		return links,fmt.Errorf("Unable to get links")
	}
	defer rows.Close()

	for rows.Next(){
		var link models.Link
		rows.Scan(&link.Id,&link.School_id,&link.Created_by,&link.Occupation,&link.Created_at,&link.Expires_at)
		links = append(links, link)
	}
	return links, nil
}

func DeleteLink(ctx context.Context, user models.User, linkID string) error{
	query :=`DELETE FROM referal_links WHERE id=? AND created_by =?`
	res,err := db.DB.ExecContext(ctx,query,linkID,user.ID)
	if err != nil{
		fmt.Println(err)
		return fmt.Errorf("Unable to delete referal link")
	}
	rowAffected,err := res.RowsAffected()
	if rowAffected == 0{
		fmt.Println(err)
		return fmt.Errorf("Unable to delete referal link")
	}
	return nil
}
func GetLinkByIdAndSchoolId(ctx context.Context, link_id string,user models.User) (models.Link, error){
var link models.Link

linkQuery := `SELECT school_id, created_by, occupation, expires_at FROM referal_links WHERE id =? AND school_id=?`
err := db.DB.QueryRowContext(ctx, linkQuery, link_id, user.School_id).Scan(&link.School_id, &link.Created_by, &link.Occupation, &link.Expires_at)
if err != nil{
	fmt.Println(err)
	return link, fmt.Errorf("There is no matching data for this request")
}

return link, nil
}

func SchoolHasLinks(ctx context.Context, user models.User) ([]models.Link, error){
var schLinks []models.Link

linkQuery := `SELECT school_id, created_by, occupation, expires_at FROM referal_links WHERE school_id =?`
row, err := db.DB.QueryContext(ctx, linkQuery, user.School_id)
if err != nil{
	return schLinks, fmt.Errorf("Referal code is needed by the school before you can register")
}
defer row.Close()
for row.Next(){
	var link models.Link
	row.Scan(&link.School_id, &link.Created_by, &link.Occupation, &link.Expires_at)
	schLinks = append(schLinks, link)
}
return schLinks, nil
}
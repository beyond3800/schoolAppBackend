package controllers

import (
	"fmt"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/models"
)

func SaveLog(log * models.AudibleLog) {
	
	query := `INSERT INTO audiblelogs(id, route, method, status, created_by, created_at) VALUES (?,?,?,?,?,?)`
	stmt,err := db.DB.Prepare(query)
	if err != nil{
		fmt.Println(err)
	}
	_,err = stmt.Exec(log.Id,log.Route,log.Method,log.Status,log.Created_by,log.Created_at)
	if err != nil{
		fmt.Println(err)
	}
}
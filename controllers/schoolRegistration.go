package controllers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/lib"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
)

type SchoolRegistration struct{
	School models.School `json:"school"`
	Admin models.User `json:"admin"`
}

func CreateSchool(c *gin.Context) {

	var sch SchoolRegistration
	// var admin models.User
	tx,err:= db.DB.Begin()

	defer func ()  {
		if err != nil{
			tx.Rollback()
		}
	}()
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to register school"})
		return
	}
	defer tx.Rollback()
	if err = c.ShouldBind(&sch); err != nil {
		fmt.Println(err.Error())
		c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid input"})
		return
	}
	errSch := util.Validate(sch.School,"name","type","city", "admission_for", "plan_id", "email", "address", "location")
	if len(errSch) > 0 {
		fmt.Println(errSch)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":errSch,"err_for":"school"})
		return
	}
	errAdmin := util.Validate(sch.Admin,"firstName","lastName","email","password")
	if len(errAdmin) > 0 {
		fmt.Println(errSch)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":errAdmin,"err_for":"admin"})
		return
	}
	isEmail := util.IsEmail(sch.School.Email)
	if !isEmail{
		err = nil
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Not a valide email","err_for":"school"})
		return
	}
	isAdminEmail := util.IsEmail(sch.Admin.Email)
	if !isAdminEmail{
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Not a valide email","err_for":"admin"})
		return
	}
	stmt,err := tx.Prepare(`INSERT INTO schools(id, name, type, city, admission_for, plan_id, email, address, location, created_at) VALUE(?,?,?,?,?,?,?,?,?,?)`) 
	if err != nil {
		
		fmt.Println(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"success":false, "error": "Unable to save data","err_for":"school"})
		return
	}
	schoolId := util.UniqueId("schools")
	created_at := time.Now()

	_,err= stmt.Exec(
		schoolId,
		sch.School.Name,
		sch.School.Type,
		sch.School.City,
		sch.School.Admission_for,
		sch.School.Plan_id,
		sch.School.Email,
		sch.School.Address,
		sch.School.Location,
		created_at)
	if err != nil {
		isExist := util.IsEmailAvailable("schools",sch.School.Email)
		if isExist {
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"This email is taken","err_for":"school"})
			return
		}
		c.JSON(http.StatusBadGateway,gin.H{"error":"Unable to save school","err_for":"school"})
		return
	}
	userStmt,err := tx.Prepare(`INSERT INTO users(id, school_id, firstName, lastName, email, role_id, password, created_at) VALUE(?,?,?,?,?,?,?,?)`)
	if err != nil{

		userExit := util.IsEmailAvailable("users",sch.Admin.Email)
		if userExit {
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"This email is taken","err_for":"admin"})
			return
		}
		fmt.Println(err.Error())
		c.JSON(http.StatusBadRequest,gin.H{"error":"Unable to insert data"})
		return
	}
	user_id := util.UniqueId("users")
	queryRow:=`SELECT id FROM roles WHERE name =?`
	var row_id string

	if err = tx.QueryRow(queryRow,"admin").Scan(&row_id); err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Error creating account"})
		return
	}
	hashPassword,err := lib.HashPassword(sch.Admin.Password)
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Error creating account"})
		return
	}
	_,err= userStmt.Exec(
		user_id,
		schoolId,
		sch.Admin.FirstName,
		sch.Admin.LastName,
		sch.Admin.Email,
		row_id,
		hashPassword,
		created_at)
	
	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to register school"})
		return
	}
		stmt,err = tx.Prepare(`UPDATE schools set created_by=? where id =?`)

	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error": "Transaction failed"})
		return
	}
	if _,err = stmt.Exec(user_id,schoolId); err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error": "Transaction failed"})
		return
	}

	if err = tx.Commit(); err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"success":false,"error": "Transaction failed"})
		return
	}
	c.JSON(http.StatusCreated,gin.H{"success":true,"message":"School registration done successfully"})
}
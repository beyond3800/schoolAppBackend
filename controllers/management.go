package controllers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/repositories"
	"github.com/beyond3800/hawk/services"
	"github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
)

func CreatePlan(c *gin.Context) {
	var plan models.Plan
	if err:= c.ShouldBind(&plan); err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Invalid input"})
		return
	}
	if errArray:= util.Validate(plan,"name","amount","duration","plan_benefit"); len(errArray)>0{
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":errArray})
		return
	}
	userID, err := util.UserCookieName()
	if err != nil {
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"User is not logged in"})
		return
	}
	ctx := c.Request.Context()
	if err := services.CreatePlan(ctx,plan,userID); err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err.Error()})
		return
	}
	c.JSON(http.StatusCreated,gin.H{"success":true, "message":"Plan created successfully"})
}
func UpdatePlan(c *gin.Context){
	var plan models.Plan
	ctx := c.Request.Context()
	id := c.Param("id")

	if _,err:= repositories.GetPlan(ctx,id); err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":err.Error()})
		return
	}
	if err:= c.ShouldBind(&plan); err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Invalid input"})
		return
	}
	updated_at := time.Now()
	if plan.Amount >= 0{
		stmt,err := db.DB.Prepare(`UPDATE plans SET amount=?, updated_at=? WHERE id =?`)
		if err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to edit plan"})
			return
		} 
		if _,err:=stmt.Exec(plan.Amount,updated_at,id); err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to edit plan"})
			return
		}
	} 
	if plan.Name != ""{
		stmt,err := db.DB.Prepare(`UPDATE plans SET name=?, updated_at=? WHERE id =? `)
		if err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to edit plan"})
			return
		} 
		if _,err:=stmt.Exec(plan.Name,updated_at,id); err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to edit plan"})
			return
		}
	} 
	if plan.Duration != ""{
		
		stmt,err := db.DB.Prepare(`UPDATE plans SET duration=?, updated_at=? WHERE id =?`)
		if err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to edit plan"})
			return
		} 
		if _,err:=stmt.Exec(plan.Duration,updated_at,id); err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to edit plan"})
			return
		}
	} 
	if plan.Plan_benefit != ""{
		
		stmt,err := db.DB.Prepare(`UPDATE plans SET plan_benefit=?, updated_at=? WHERE id =?`)
		if err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to edit plan"})
			return
		} 
		if _,err:=stmt.Exec(plan.Plan_benefit,updated_at,id); err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to edit plan"})
			return
		}
	}
	
	c.JSON(http.StatusAccepted,gin.H{"success":true,"message":"Plan edited successfully"})
}
func Plans(c *gin.Context){
	var plans []models.Plan
	query :=`SELECT id, name, amount, duration, created_by, plan_benefit, created_at FROM plans`
	rows,err:= db.DB.Query(query)
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to get plans"})
		return
	}
	defer rows.Close()
	for rows.Next(){
		var p models.Plan
		rows.Scan(&p.Id,&p.Name,&p.Amount,&p.Duration,&p.Created_by,&p.Plan_benefit,&p.Created_at)
		plans = append(plans, p)
	}
	if len(plans) < 1{
		c.JSON(http.StatusAccepted,gin.H{"success":true,"message":"No plan created yet"})
		return
	}
	c.JSON(http.StatusAccepted,gin.H{"success":true,"message":plans})
}


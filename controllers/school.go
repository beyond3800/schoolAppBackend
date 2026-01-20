package controllers

import (
	"fmt"
	"net/http"

	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/services"
	"github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
)

type SchoolDashboard struct{
	SchoolDetails models.School
	SchoolUsers []models.User
}
func SchoolIndex(c *gin.Context) {
	ctx := c.Request.Context()
	userCookieName,err := util.UserCookieName()
	if err !=nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":err})
		return
	}
	userID,isExist := c.Get(userCookieName)
	if !isExist {
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"User is not logged in"})
		return
	}
	user,err := services.UserProfile(ctx,userID.(string))
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err.Error()})
		return
	}
	var schDetails SchoolDashboard
	
	school,err := services.GetSchool(ctx, user.School_id)
	schoolUsers, err := services.SchoolHasUsers(ctx,user) 

	schDetails.SchoolDetails = school
	schDetails.SchoolUsers =schoolUsers
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err.Error()})
		return
	}
	c.JSON(http.StatusAccepted,gin.H{"success":true, "message":schDetails})
}



package controllers

import (
	"fmt"
	"net/http"

	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/services"
	"github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
)


func CreateRole(c *gin.Context) {

	var role models.Role
		userCookieName,err := util.UserCookieName()
	if err !=nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":err})
		return
	}
	user_id,isExist := c.Get(userCookieName)
	if !isExist {
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"User is not logged in"})
		return
	}
	user,err := services.UserProfile(c,user_id.(string))
	if err !=nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err.Error()})
		return
	}
	if err := c.ShouldBind(&role); err != nil {
		fmt.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid inputs"})
		return
	}
	if err := util.Validate(role, "name"); err != nil {
		fmt.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err})
		return
	}
	ctx := c.Request.Context()
	err = services.CreateRole(ctx,role,user)
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Role created successfully"})
}
func AllRoles(c *gin.Context){
	ctx:= c.Request.Context()
	roles,err := services.GetRoles(ctx)
	if err != nil {
		c.JSON(http.StatusAccepted,gin.H{"success":false,"error":err.Error()})
		return
	}
	c.JSON(http.StatusAccepted,gin.H{"success":true,"message":roles})


}
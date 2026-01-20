package controllers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/beyond3800/hawk/auth"
	"github.com/beyond3800/hawk/config"
	"github.com/beyond3800/hawk/lib"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/services"
	"github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
)

func UserProfile(c *gin.Context) {
	ctx := c.Request.Context()
	name,err := util.UserCookieName()
	if err != nil{
		c.JSON(http.StatusBadGateway, gin.H{"success":false,"error":err})
	}
	user_id,isExist := c.Get(name)
	if !isExist{
		c.JSON(http.StatusBadGateway, gin.H{"success":false,"error":"You are not logged in"})
	}
	user,err := services.UserProfile(ctx,user_id.(string))
	if err != nil{
		c.JSON(http.StatusBadGateway, gin.H{"success":false,"error":err.Error()})
	}
	c.JSON(http.StatusOK, gin.H{"success":true,"message":user})
}

func CreateUser(c *gin.Context) {
	var u models.User
	referal_code := c.Param("referal_code")
	ctx := c.Request.Context()
	link,err := services.GetLink(ctx,referal_code)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"success":false,"error": err})
		return
	}
	if link.Expires_at.Valid && time.Now().After(link.Expires_at.Time){
		c.JSON(http.StatusBadRequest, gin.H{"success":false,"error": "This referal code has been used"})
		return
	}
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success":false,"error": "Invalid inputs"})
		return
	}
	if err:= util.Validate(u, "firstName", "lastName", "email", "password", "occupation"); len(err)>0{
		c.JSON(http.StatusBadRequest, gin.H{ "success": false, "error": err})
		return
	}
	role,err := services.ShowRole(ctx,"user")
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{ "success": false,"error": err.Error()})
		return
	}
	if err := services.CreateUserWithLink(ctx, u, role,link); err !=nil{
		c.JSON(http.StatusBadRequest, gin.H{ "success": false,"error": err.Error()})
		return
	}

	token,_:= auth.Auth(u.ID)
	c.JSON(http.StatusOK, gin.H{"success":true,"message":token})
}

func UpdateUser(c *gin.Context) {
	var u models.User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success":false,"error": err.Error()})
		return
	}
	ctx := c.Request.Context()
	updatedUser, err := services.UpdateUser(ctx,u)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"success":false,"error": err.Error()})
	}
	c.JSON(http.StatusOK, gin.H{"success":true,"message":updatedUser})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	ctx := c.Request.Context()
	if err := services.DeleteUser(ctx, id); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"success":false,"error": err.Error()})
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}
func Login(c *gin.Context) {
	type LoginDetails struct{
		Email string `json:"email"`
		Password string `json:"password"`
	}
	var loginDetails LoginDetails
	if err:=c.ShouldBind(&loginDetails); err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Invalid inputs"})
		return
	}
	errArray:= util.Validate(loginDetails,"email","password")
	if len(errArray) > 0{
		fmt.Println(errArray)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":errArray})
		return
	}
	if isEmail := util.IsEmail(loginDetails.Email); !isEmail{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Not a valid email"})
		return
	}
	ctx := c.Request.Context()
	user,err := services.UserProfile(ctx,loginDetails.Email) 
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Incorrect credentials form here"})
		return
	}
	err = lib.PasswordVerify(loginDetails.Password,user.Password)
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Incorrect credentials"})
		return
	}
	token,err := auth.Auth(user.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Unable to login"})
		return
	}
	c.JSON(http.StatusAccepted,gin.H{"success":true,"token":token})
}

func Logout(c *gin.Context){
	user_token,err := c.Cookie("schoolAppToken")
	rdb := config.ConnectRedis()
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Unable to logout"})
		return
	}
	tokenDetails,err := auth.ValidateToken(user_token)
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Unable to logout"})
		return
	}
	// cxt := c.Request.Context()
	if err := services.BlacklistToken(rdb,tokenDetails.Jti,time.Until(tokenDetails.Exp));
		err != nil{
			fmt.Println(err)
			c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Unable to logout"})
			return
		}
	c.JSON(http.StatusAccepted,gin.H{"success":true, "message":"Logout successfully"})
}



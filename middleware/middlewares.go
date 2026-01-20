package middleware

import (
	"net/http"

	"github.com/beyond3800/hawk/auth"
	"github.com/beyond3800/hawk/config"
	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/services"
	_ "github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
)

func UsersMiddleware() gin.HandlerFunc{
	return func(c *gin.Context) {
		tokenString,_:= c.Cookie("schoolAppToken")
		if _,err:= auth.ValidateToken(tokenString); err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"err":"You are not login in"})
			c.Abort()
			return
		}
		c.Next()
	}
}
func ManagementMiddleware() gin.HandlerFunc{
	return  func(ctx *gin.Context) {
		tokenString,_:=ctx.Cookie("schoolAppToken")
		tokenDetail,_:= auth.ValidateToken(tokenString)
		var role_id string
		userQuery :=`SELECT role_id FROM users WHERE id =?`
		if err := db.DB.QueryRow(userQuery,tokenDetail.User_id).Scan(&role_id); err != nil{
			ctx.JSON(http.StatusUnauthorized,gin.H{"success":false,"error":"Unauthorised access"})
			ctx.Abort()
			return
		}
		var role_name string
		roleQuery :=`SELECT name FROM roles WHERE id =?`
		if err := db.DB.QueryRow(roleQuery,role_id).Scan(&role_name); err !=nil{
			ctx.JSON(http.StatusUnauthorized,gin.H{"success":false,"error":"Unauthorised access"})
			ctx.Abort()
			return
		}
		if role_name != "management"{
			ctx.JSON(http.StatusUnauthorized,gin.H{"success":false,"error":"Unauthorised access"})
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}
func GuestMiddleware() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		token,_:= ctx.Cookie("schoolAppToken")
		rdb := config.ConnectRedis()
		if token != ""{
			tokenDetail,err:= auth.ValidateToken(token)
			if err != nil{
				ctx.JSON(http.StatusBadGateway,gin.H{"success":false,"error":"Unknown access"})
				ctx.Abort()
				return
			}
			isBlackListed, err := services.IsBlackListed(rdb, tokenDetail.Jti)
			if err != nil {
				ctx.JSON(http.StatusBadGateway,gin.H{"success":false,"error":"You are currently logged in"})
				ctx.Abort()
				return
			}
			if !isBlackListed{
				ctx.JSON(http.StatusBadGateway,gin.H{"success":false,"error":"You are currently logged in"})
				ctx.Abort()
				return
			}
		}
		
	}
}
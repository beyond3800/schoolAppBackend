package middleware

import (
	"fmt"
	"net/http"

	"github.com/beyond3800/hawk/auth"
	"github.com/beyond3800/hawk/services"
	_ "github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func Auth(rdb *redis.Client) gin.HandlerFunc{

	return func(ctx *gin.Context) {
		userToken,err := ctx.Cookie("schoolAppToken")
		if err != nil{
			ctx.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"You are not logged in"})
			ctx.Abort()
			return 
		}
		tokenDetail,err := auth.ValidateToken(userToken)
		if err != nil{
			fmt.Println(err)
			ctx.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"You are not logged in"})
			ctx.Abort()
			return 
		}
		
		isBlackListed, err := services.IsBlackListed(rdb,tokenDetail.Jti)
		if err != nil{
			fmt.Println(err)
			ctx.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Expired Token login"})
			ctx.Abort()
			return 
		}
		if isBlackListed{
			ctx.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Expired Token login"})
			ctx.Abort()
			return 
		}
		ctx.Set("user_id",tokenDetail.User_id)
		ctx.Next()
	}
}
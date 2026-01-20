package middleware

import (
	"fmt"
	"time"

	"github.com/beyond3800/hawk/auth"
	"github.com/beyond3800/hawk/controllers"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
)

func AudibleLog() gin.HandlerFunc{
	return func(ctx *gin.Context) {
		var log  models.AudibleLog
		ctx.Next()
		log.Id = util.UniqueId("audibleLogs")
		log.Route = ctx.Request.URL.String()
		log.Method = ctx.Request.Method
		var status string
		statusCode := ctx.Writer.Status()
		if statusCode >= 300 && statusCode < 400   {
			status = "pending"
		}else if statusCode >= 400{
			status = "failed"
		}else{
			status = "success"
		}
		log.Status = status
		var user_id string
		userToken,err := ctx.Cookie("schoolAppToken")
		if err != nil{
			fmt.Println(err)
			user_id = ""
		}
		
		if userToken != ""{
			tokenDetail,err:= auth.ValidateToken(userToken)
			if err != nil{
				fmt.Println(err)
				user_id = ""
			}
			user_id = tokenDetail.User_id
		}
		created_at := time.Now()
		log.Created_by = user_id
		log.Created_at = created_at
		controllers.SaveLog(&log)
	}
	
}
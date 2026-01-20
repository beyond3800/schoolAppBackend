package routes

import (
	"time"

	"github.com/beyond3800/hawk/config"
	"github.com/beyond3800/hawk/controllers"
	"github.com/beyond3800/hawk/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()
	rdb := config.ConnectRedis()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(middleware.AudibleLog())
	
	protected:= r.Group("/")
	guestRoutes := r.Group("/auth")
	protected.Use(middleware.UsersMiddleware())
	protected.Use(middleware.Auth(rdb))
	protected.POST("/logout",controllers.Logout)
	protected.POST("generate-link",controllers.GenerateInviteLink)
	protected.GET("/generated-invite-links",controllers.GetReferalLink)
	protected.DELETE("/clear-invite-links",controllers.DeleteUserReferalLink)
	protected.GET("/schoolreferal-links",controllers.AllSchoolLinks)
	protected.GET("/user-profile",controllers.UserProfile)
	protected.GET("/school-links",controllers.AllSchoolLinks)
	protected.GET("/school-details",controllers.SchoolIndex)
	// management routes
	managements := r.Group("/")
	managements.Use(middleware.Auth(rdb))
	managements.Use(middleware.ManagementMiddleware())
	managements.POST("role",controllers.CreateRole)
	// managements.GET("users", controllers.GetUsers)
	managements.POST("plan",controllers.CreatePlan)
	managements.PUT("plan/:id",controllers.UpdatePlan)
	managements.GET("roles",controllers.AllRoles)
	managements.GET("plans",controllers.Plans)

	r.POST("/user/:referal_code", controllers.CreateUser)
	r.PUT("/user", controllers.UpdateUser)
	r.DELETE("/user/:id", controllers.DeleteUser)
	guestRoutes.Use(middleware.GuestMiddleware())
	guestRoutes.POST("school-registration",controllers.CreateSchool)
	guestRoutes.POST("login",controllers.Login)
	return r
}

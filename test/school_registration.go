package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/routes"
	"github.com/beyond3800/hawk/types"
	"github.com/gin-gonic/gin"
)

func TestSchoolRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router:= routes.SetupRoutes()
	payload := types.SchoolRegistration{
		School: models.School{
		Name:"crown",
		Type:"private",
		City:"lagos",
		Admission_for:"all",
		Email:"crowns@gmail.com",
		Address:"no 9 tijani street",
		Plan_id:"hhhhh",
		Location:"jjjjj"},

		Admin: models.User{
		FirstName:"Adebayo",
		LastName:"Odunayo",
		Email:"adebayo@gmail.com",
		Password:"123456789"},
	}
	body,_ := json.Marshal(payload)
	req,_ := http.NewRequest("POST","/school-registration",bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w:= httptest.NewRecorder()
	router.ServeHTTP(w,req)
}
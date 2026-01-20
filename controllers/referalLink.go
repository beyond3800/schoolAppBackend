package controllers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/services"
	"github.com/beyond3800/hawk/util"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)


func GenerateInviteLink(c *gin.Context){
	type Link struct{
		Occupation string `json:"occupation"`
	}
	
	var link Link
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
	user,err:= services.UserProfile(c,user_id.(string))
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"User is not logged in"})
		return
	}
	if err := c.ShouldBind(&link); err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Invalid input"})
		return
	}
	if link.Occupation == ""{
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Occupation is needed for the creation of link"})
		return
	}
	ctx := c.Request.Context()
	id, err := services.CreateLink(ctx,link.Occupation,user);
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":err})
		return
	}
	if err := godotenv.Load(); err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false,"error":"Unable to generate link"})
		return
	}
	base_url := os.Getenv("FRONTEND_URL")
	link_url := fmt.Sprintf(`%sschoolapp/general/auth/signup?referal_code=%s`,base_url,id)
	c.JSON(http.StatusCreated,gin.H{"success":true,"message":link_url})
}

func GetReferalLink(c *gin.Context){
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
	ctx := c.Request.Context()
	user,err := services.UserProfile(ctx,user_id.(string))
	if err !=nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err})
		return
	}
	type AllLinks struct{
		UsedLinks   []models.Link `json:"usedLinks"`
		UnusedLinks []models.Link `json:"unusedLinks"`
		UserLinks   []models.Link `json:"userLinks"`
	}
	var allLinks AllLinks

	links,err := services.GetLinksByUserId(ctx,user)
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err})
	}
	allLinks.UserLinks = append(allLinks.UserLinks, links...)
	if len(allLinks.UserLinks)>0{
		for _,link:=range allLinks.UserLinks{
			if link.Expires_at.Valid && time.Now().After(link.Expires_at.Time) {
				allLinks.UsedLinks = append(allLinks.UsedLinks, link)
			}else {
				allLinks.UnusedLinks = append(allLinks.UnusedLinks, link)
			}
		}
		
	}
	
	c.JSON(http.StatusAccepted,gin.H{"success":true,"message":allLinks})
}

func DeleteUserReferalLink(c *gin.Context){
	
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
	user,err:= services.UserProfile(c, user_id.(string))
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"User is not logged in"})
		return
	}
	var links_id []string
	err = c.ShouldBind(&links_id)
	if err != nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Invalid inputs"})
		return
	}
	ctx := c.Request.Context()
	if len(links_id) > 1 {
		for _,link_id := range links_id{
			
			link, err := services.GetLinkByIdAndSchoolId(ctx,link_id,user)
			if err != nil{
				fmt.Println(err)
				c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err.Error()})
				return
			}
			err = services.DeleteLink(ctx,user,link.Id)
			if err != nil{
				c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Unable to delete referal link"})
				return
			}
		}
		c.JSON(http.StatusAccepted,gin.H{"success":true,"message":"The referal links has been deleted successfully"})
	}else{
		link,err := services.GetLinkByIdAndSchoolId(ctx,links_id[0],user)
		if err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err.Error()})
			return
		}
		fmt.Println(link)
		if err := services.DeleteLink(ctx,user,links_id[0]);
		err != nil{
			c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":err})
			return
		}
		c.JSON(http.StatusAccepted,gin.H{"success":true,"message":"The referal link has been deleted successfully"})
	}
	

}

func AllSchoolLinks(c *gin.Context){
	type AllLinks struct{
		UsedLinks   []models.Link `json:"usedLinks"`
		UnusedLinks []models.Link `json:"unusedLinks"`
		UserLinks   []models.Link `json:"userLinks"`
	}
	var allLinks AllLinks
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
	user,err:= services.UserProfile(c,user_id.(string))
	if err != nil{
		fmt.Println(err)
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"User is not logged in"})
		return
	}
	ctx := c.Request.Context()
	links,err := services.SchoolHasLinks(ctx, user)
	if err !=nil{
		c.JSON(http.StatusBadRequest,gin.H{"success":false, "error":"Unable to get school's referal links"})
		return
	}
	allLinks.UserLinks = append(allLinks.UserLinks, links...)
	
	if len(allLinks.UserLinks)>0{
		for _,link:=range allLinks.UserLinks{
			if link.Expires_at.Valid && time.Now().After(link.Expires_at.Time) {
				allLinks.UsedLinks = append(allLinks.UsedLinks, link)
			}else {
				allLinks.UnusedLinks = append(allLinks.UnusedLinks, link)
			}
		}	
	}
	c.JSON(http.StatusAccepted,gin.H{"success":true,"message":allLinks})
}
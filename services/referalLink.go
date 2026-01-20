package services

import (
	"context"
	"time"

	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/repositories"
)

func GetLink(ctx context.Context, link_id string) (models.Link, error){
	ctx, cancel := context.WithTimeout(ctx, 3 *time.Second)
	defer cancel()
	link,err:= repositories.GetLink(ctx,link_id)
	if err != nil{
		return link, err
	}
	return link, nil
}
func GetLinkByIdAndSchoolId(ctx context.Context, link_id string,user models.User) (models.Link, error){
	ctx, cancel := context.WithTimeout(ctx, 3 *time.Second)
	defer cancel()
	link,err:= repositories.GetLinkByIdAndSchoolId(ctx,link_id,user)
	if err != nil{
		return link, err
	}
	return link, nil
}
func CreateLink(ctx context.Context, occupation string, user models.User) (string, error){
	ctx, cancel := context.WithTimeout(ctx, 3 *time.Second)
	defer cancel()
	id, err := repositories.CreateLink(ctx, occupation, user)
	if err != nil{
		return "", err
	}
	return id, nil
}
func GetLinksByUserId(ctx context.Context, user models.User) ([]models.Link, error){

	ctx, cancel := context.WithTimeout(ctx, 3 *time.Second)
	defer cancel()
	links, err := repositories.GetLinksByUserId(ctx,user)
	if err != nil{
		return links, err
	}
	return links, nil
}
func DeleteLink(ctx context.Context, user models.User, linkID string) error{
	ctx, cancel := context.WithTimeout(ctx, 3 *time.Second)
	defer cancel()
	err := repositories.DeleteLink(ctx,user,linkID)
	if err != nil{
		return err
	}
	return nil
}
func SchoolHasLinks(ctx context.Context, user models.User) ([]models.Link, error){
	ctx, cancel := context.WithTimeout(ctx, 3* time.Second)
	defer cancel()
	links,err := repositories.SchoolHasLinks(ctx,user)
	if err != nil{
		return links, err
	}
	return links, nil
}

// func UpdateReferalLink(ctx context.Context, link_id string) error{
// 	ctx, cancel := context.WithTimeout(ctx, 3 *time.Second)
// 	defer cancel()
// 	err := repositories.UpdateReferalLink(ctx,link_id)
// 	if err != nil{
// 		return err
// 	}
// 	return nil
// }
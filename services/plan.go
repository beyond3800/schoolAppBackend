package services

import (
	"context"
	"time"

	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/repositories"
)

func CreatePlan(ctx context.Context, plan models.Plan, userID string) error{
	ctx, cancel := context.WithTimeout(ctx, 3* time.Second)
	defer cancel()
	err := repositories.CreatePlan(ctx,plan,userID)
	if err != nil {
		return err
	}
	return nil
}
func GetPlan(ctx context.Context, planID string) (models.Plan, error){
	ctx,cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	plan, err := repositories.GetPlan(ctx,planID)
	if err != nil{
		return plan, err
	}
	return plan, nil
}
func GetPlans(ctx context.Context) ([]models.Plan, error){
	ctx,cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	plans, err := repositories.GetPlans(ctx)
	if err != nil{
		return plans, err
	}
	return plans, nil
}
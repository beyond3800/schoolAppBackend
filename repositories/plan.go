package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/beyond3800/hawk/db"
	"github.com/beyond3800/hawk/models"
	"github.com/beyond3800/hawk/util"
)

func CreatePlan(ctx context.Context, plan models.Plan, userID string) error{
	created_at := time.Now()
	id:= util.UniqueId("plans")
	query := `INSERT INTO plans(id, name, amount, duration, plan_benefit, created_at, created_by) VALUES (?,?,?,?,?,?,?)`

	stmt,err:= db.DB.PrepareContext(ctx, query)
	if err != nil{
		return fmt.Errorf("Unable to create plan")
	}
	if _,err:= stmt.ExecContext(ctx, id,plan.Name,plan.Amount,plan.Duration,plan.Plan_benefit,created_at,userID); err != nil{
		fmt.Println(err)
		return fmt.Errorf("Unable to create plan")
	}
	return nil
}
func GetPlan(ctx context.Context, planID string) (models.Plan, error){
	var plan models.Plan
	planQuery := `SELECT id,name,amount,duration,created_by,plan_benefit,created_at,updated_at FROM plans WHERE id = ?`
	err := db.DB.QueryRowContext(ctx,planQuery,planID).Scan(
		&plan.Id,
		&plan.Name,
		&plan.Amount,
		&plan.Duration,
		&plan.Created_by,
		&plan.Plan_benefit,
		&plan.Created_at,
		&plan.Updated_at); 
	if err != nil{
		return plan, fmt.Errorf("This plan does not exist")
	}
	return plan, nil
}
func GetPlans(ctx context.Context) ([]models.Plan, error){
	var plans []models.Plan
	query := `SELECT id,name,amount,duration,created_by,plan_benefit,created_at,updated_at FROM plans`
	rows,err := db.DB.QueryContext(ctx,query); 
	if err != nil{
		return plans, fmt.Errorf("Unable to get plans")
	}
	defer rows.Close()
	for rows.Next(){
		var plan models.Plan
		rows.Scan(
			&plan.Id,
			&plan.Name,
			&plan.Amount,
			&plan.Duration,
			&plan.Created_by,
			&plan.Plan_benefit,
			&plan.Created_at,
			&plan.Updated_at)
		plans = append(plans, plan)
	}
	return plans,nil
}
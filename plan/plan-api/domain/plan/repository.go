package plan

import "context"

type PlanRepository interface {
	GetAllPlanBy(ctx context.Context, userName string) ([]*Plan, error)
	GetPlan(ctx context.Context, idPlanId string, userName string) (*Plan, error)
	CreateNewPlan(ctx context.Context, p Plan) (string, error)
	DeletePlan(ctx context.Context, idPlanId string, userName string) error
	AddTodo(ctx context.Context, idPlanId string, t Todo) error
	UpdateTodo(ctx context.Context, idPlanId string, t Todo) error
	UpdateTodoStatus(ctx context.Context, idPlanId string, todoId string, status TodoStatus) error
	RemoveTodo(ctx context.Context, idPlanId string, todoId string) error
}

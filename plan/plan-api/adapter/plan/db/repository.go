package db

import (
	"context"
	"database/sql"
	"errors"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/domain/plan"

	"github.com/google/uuid"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/logging"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/pkg/database"
)

var logger = logging.GetLoggerInstanceForComponentByTypeName("PlanPostgresRepository")

// PlanPostgresRepository runs its statements with the caller's context, so that
// their spans join the caller's trace, but detached from its cancellation: a
// client that disconnects does not interrupt a statement.
type PlanPostgresRepository struct {
	ConnectionString string
	// Traced reports every statement as a client span of the caller's trace.
	Traced bool
}

func (r *PlanPostgresRepository) GetAllPlanBy(ctx context.Context, userName string) ([]*plan.Plan, error) {
	ctx = context.WithoutCancel(ctx)

	result := make([]*plan.Plan, 0)

	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return result, err
	}

	query, err := db.PrepareContext(ctx, "SELECT id, user_name, title, date FROM plan WHERE user_name = $1")
	if err != nil {
		return result, err
	}

	rows, err := query.QueryContext(ctx, userName)
	if err != nil {
		logger.LogErrorFor(err)
	}
	result = buildPlans(rows)

	database.CloseResources(rows, query, db)

	for _, p := range result {
		p.Todos, err = r.loadTodosFor(ctx, p.Id)
		if err != nil {
			return result, err
		}
	}

	return result, err
}

func (r *PlanPostgresRepository) GetPlan(ctx context.Context, idPlanId string, userName string) (*plan.Plan, error) {
	ctx = context.WithoutCancel(ctx)
	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return nil, err
	}

	query, err := db.PrepareContext(ctx, "SELECT id, user_name, title, date FROM plan WHERE id = $1 AND user_name = $2")
	if err != nil {
		return nil, err
	}

	rows, err := query.QueryContext(ctx, idPlanId, userName)
	if err != nil {
		logger.LogErrorFor(err)
	}
	results := buildPlans(rows)

	database.CloseResources(rows, query, db)

	if len(results) == 0 {
		return nil, errors.New("plan with id " + idPlanId + " not found")
	}

	result := results[0]
	result.Todos, err = r.loadTodosFor(ctx, idPlanId)
	return result, err
}

func (r *PlanPostgresRepository) loadTodosFor(ctx context.Context, planId string) ([]*plan.Todo, error) {
	result := make([]*plan.Todo, 0)

	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return result, err
	}

	query, err := db.PrepareContext(ctx, "SELECT id, user_name, date, content, status FROM todo WHERE plan_id = $1")
	if err != nil {
		return result, err
	}

	rows, err := query.QueryContext(ctx, planId)
	if err != nil {
		logger.LogErrorFor(err)
	}

	for rows.Next() {
		var t plan.Todo
		var status string
		//todo han\dle the error there
		rows.Scan(&t.Id, &t.UserName, &t.Date, &t.Content, &status)
		t.Date = t.Date.UTC()
		t.Status = plan.TodoStatus(status)
		result = append(result, &t)
	}

	database.CloseResources(rows, query, db)
	return result, err
}

func buildPlans(rows *sql.Rows) []*plan.Plan {
	result := make([]*plan.Plan, 0)
	for rows.Next() {
		var p plan.Plan
		rows.Scan(&p.Id, &p.UserName, &p.Title, &p.Date)
		p.Date = p.Date.UTC()
		p.Todos = []*plan.Todo{}
		result = append(result, &p)
	}
	return result
}

func (r *PlanPostgresRepository) CreateNewPlan(ctx context.Context, p plan.Plan) (string, error) {
	ctx = context.WithoutCancel(ctx)
	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return "", err
	}

	id, _ := uuid.NewRandom()
	planId := id.String()

	query, err := db.PrepareContext(ctx, "INSERT INTO plan (id, user_name, title, date) VALUES ($1, $2, $3, $4)")
	if err != nil {
		return "", err
	}

	_, err = query.ExecContext(ctx, planId, p.UserName, p.Title, p.Date)
	if err != nil {
		logger.LogErrorFor(err)
	}
	database.CloseResources(nil, query, db)
	return planId, err
}

func (r *PlanPostgresRepository) DeletePlan(ctx context.Context, idPlanId string, userName string) error {
	ctx = context.WithoutCancel(ctx)
	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return err
	}

	query, err := db.PrepareContext(ctx, "DELETE FROM plan WHERE id = $1 AND user_name = $2")
	if err != nil {
		return err
	}

	_, err = query.ExecContext(ctx, idPlanId, userName)
	if err != nil {
		logger.LogErrorFor(err)
	}
	database.CloseResources(nil, query, db)
	return err
}

func (r *PlanPostgresRepository) AddTodo(ctx context.Context, idPlanId string, t plan.Todo) error {
	ctx = context.WithoutCancel(ctx)
	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return err
	}

	query, err := db.PrepareContext(ctx, "INSERT INTO todo (id, plan_id, user_name, date, content, status) VALUES ($1, $2, $3, $4, $5, $6)")
	if err != nil {
		return err
	}

	_, err = query.ExecContext(ctx, t.Id, idPlanId, t.UserName, t.Date, t.Content, string(t.Status))
	if err != nil {
		logger.LogErrorFor(err)
	}
	database.CloseResources(nil, query, db)
	return err
}

func (r *PlanPostgresRepository) UpdateTodo(ctx context.Context, idPlanId string, t plan.Todo) error {
	ctx = context.WithoutCancel(ctx)
	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return err
	}

	query, err := db.PrepareContext(ctx, "UPDATE todo SET content = $1, date = $2 WHERE id = $3 AND plan_id = $4")
	if err != nil {
		return err
	}

	_, err = query.ExecContext(ctx, t.Content, t.Date, t.Id, idPlanId)
	if err != nil {
		logger.LogErrorFor(err)
	}
	database.CloseResources(nil, query, db)
	return err
}

func (r *PlanPostgresRepository) UpdateTodoStatus(ctx context.Context, idPlanId string, todoId string, status plan.TodoStatus) error {
	ctx = context.WithoutCancel(ctx)
	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return err
	}

	query, err := db.PrepareContext(ctx, "UPDATE todo SET status = $1 WHERE id = $2 AND plan_id = $3")
	if err != nil {
		return err
	}

	_, err = query.ExecContext(ctx, string(status), todoId, idPlanId)
	if err != nil {
		logger.LogErrorFor(err)
	}
	database.CloseResources(nil, query, db)
	return err
}

func (r *PlanPostgresRepository) RemoveTodo(ctx context.Context, idPlanId string, todoId string) error {
	ctx = context.WithoutCancel(ctx)
	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return err
	}

	query, err := db.PrepareContext(ctx, "DELETE FROM todo WHERE id = $1 AND plan_id=$2")
	if err != nil {
		return err
	}

	_, err = query.ExecContext(ctx, todoId, idPlanId)
	if err != nil {
		logger.LogErrorFor(err)
	}
	database.CloseResources(nil, query, db)
	return err
}

// PurgeUser deletes every plan of the given user (todos go with them through
// ON DELETE CASCADE) and returns the number of plans removed.
func (r *PlanPostgresRepository) PurgeUser(ctx context.Context, userName string) (int, error) {
	ctx = context.WithoutCancel(ctx)
	db, err := database.GetDatabaseConnectionFor(r.ConnectionString, r.Traced)
	if err != nil {
		return 0, err
	}

	query, err := db.PrepareContext(ctx, "DELETE FROM plan WHERE user_name = $1")
	if err != nil {
		return 0, err
	}

	result, err := query.ExecContext(ctx, userName)
	database.CloseResources(nil, query, db)
	if err != nil {
		logger.LogErrorFor(err)
		return 0, err
	}
	affected, err := result.RowsAffected()
	return int(affected), err
}

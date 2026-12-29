package plan

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/web/server"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/domain/plan"
	"github.com/stretchr/testify/mock"
)

const testUser = "valerio.vaudi"

func setupRouter(repo plan.PlanRepository) *gin.Engine {
	r := gin.Default()
	r.Use(func(c *gin.Context) {
		userName := testUser
		c.Set("user", security.User{UserName: &userName})
		c.Next()
	})
	RegisterEndpoints(r, &server.GinContextToPlainContextFactory{}, repo)
	return r
}

// mockRepo keeps the contexts apart from the expectations: only the tracing
// test looks at them.
type mockRepo struct {
	mock.Mock
	contexts []context.Context
}

func (m *mockRepo) GetAllPlanBy(ctx context.Context, userName string) ([]*plan.Plan, error) {
	m.contexts = append(m.contexts, ctx)
	args := m.Called(userName)
	return args.Get(0).([]*plan.Plan), args.Error(1)
}

func (m *mockRepo) GetPlan(ctx context.Context, id string, userName string) (*plan.Plan, error) {
	m.contexts = append(m.contexts, ctx)
	args := m.Called(id, userName)
	return args.Get(0).(*plan.Plan), args.Error(1)
}

func (m *mockRepo) CreateNewPlan(ctx context.Context, p plan.Plan) (string, error) {
	m.contexts = append(m.contexts, ctx)
	args := m.Called(p)
	return args.String(0), args.Error(1)
}

func (m *mockRepo) AddTodo(ctx context.Context, planId string, t plan.Todo) error {
	m.contexts = append(m.contexts, ctx)
	args := m.Called(planId, t)
	return args.Error(0)
}

func (m *mockRepo) UpdateTodo(ctx context.Context, planId string, t plan.Todo) error {
	m.contexts = append(m.contexts, ctx)
	args := m.Called(planId, t)
	return args.Error(0)
}

func (m *mockRepo) UpdateTodoStatus(ctx context.Context, planId string, todoId string, status plan.TodoStatus) error {
	m.contexts = append(m.contexts, ctx)
	args := m.Called(planId, todoId, status)
	return args.Error(0)
}

func (m *mockRepo) RemoveTodo(ctx context.Context, planId string, todoId string) error {
	m.contexts = append(m.contexts, ctx)
	args := m.Called(planId, todoId)
	return args.Error(0)
}

func (m *mockRepo) DeletePlan(ctx context.Context, planId string, userName string) error {
	m.contexts = append(m.contexts, ctx)
	args := m.Called(planId, userName)
	return args.Error(0)
}

package plan

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mrflick72/onlyone-portal/plan/plan-service/domain/plan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel/trace"
)

func TestEveryRepositoryCallRunsInTheTraceOfItsRequest(t *testing.T) {
	const planPath = "/api/plan/plan-id"
	const todoPath = planPath + "/todo/todo-id"
	cases := []struct {
		name, method, path, body string
		repositoryCalls          int
	}{
		{"list plans", http.MethodGet, "/api/plan", "", 1},
		{"get plan", http.MethodGet, planPath, "", 1},
		{"create plan", http.MethodPost, "/api/plan", `{"title":"t","date":"2026-04-29"}`, 1},
		{"delete plan", http.MethodDelete, planPath, "", 1},
		{"add todo", http.MethodPut, planPath + "/todo", `{"content":"c","date":"2026-04-29"}`, 1},
		{"update todo", http.MethodPut, todoPath, `{"content":"c","date":"2026-04-29"}`, 1},
		{"change todo status", http.MethodPut, todoPath + "/status", `{"status":"IN_PROGRESS"}`, 2},
		{"remove todo", http.MethodDelete, todoPath, "", 1},
	}
	requestSpan := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}})

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := &mockRepo{}
			repo.On("GetAllPlanBy", mock.Anything).Return([]*plan.Plan{}, nil)
			repo.On("GetPlan", mock.Anything, mock.Anything).Return(aPlanWithTodo("todo-id", plan.StatusTodo), nil)
			repo.On("CreateNewPlan", mock.Anything).Return("plan-id", nil)
			repo.On("DeletePlan", mock.Anything, mock.Anything).Return(nil)
			repo.On("AddTodo", mock.Anything, mock.Anything).Return(nil)
			repo.On("UpdateTodo", mock.Anything, mock.Anything).Return(nil)
			repo.On("UpdateTodoStatus", mock.Anything, mock.Anything, mock.Anything).Return(nil)
			repo.On("RemoveTodo", mock.Anything, mock.Anything).Return(nil)

			req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
			req = req.WithContext(trace.ContextWithSpanContext(req.Context(), requestSpan))
			w := httptest.NewRecorder()
			setupRouter(repo).ServeHTTP(w, req)

			assert.Less(t, w.Code, 300)
			assert.Len(t, repo.contexts, c.repositoryCalls)
			for _, ctx := range repo.contexts {
				assert.Equal(t, requestSpan, trace.SpanContextFromContext(ctx))
			}
		})
	}
}

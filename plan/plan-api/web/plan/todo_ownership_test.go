package plan

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/web/server"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/domain/plan"
	"github.com/stretchr/testify/assert"
)

// Every route that changes a todo: a new one belongs here too.
var todoChanges = []struct{ name, method, path, body string }{
	{"add todo", http.MethodPut, "/api/plan/plan-id/todo", `{"content":"c","date":"2026-04-29"}`},
	{"update todo", http.MethodPut, "/api/plan/plan-id/todo/todo-id", `{"content":"c","date":"2026-04-29"}`},
	{"change todo status", http.MethodPut, "/api/plan/plan-id/todo/todo-id/status", `{"status":"IN_PROGRESS"}`},
	{"remove todo", http.MethodDelete, "/api/plan/plan-id/todo/todo-id", ""},
}

func assertNoTodoChanged(t *testing.T, repo *mockRepo) {
	for _, method := range []string{"AddTodo", "UpdateTodo", "UpdateTodoStatus", "RemoveTodo"} {
		repo.AssertNotCalled(t, method)
	}
}

func TestTodosOfAPlanTheUserDoesNotOwnCannotBeChanged(t *testing.T) {
	for _, c := range todoChanges {
		t.Run(c.name, func(t *testing.T) {
			repo := &mockRepo{}
			repo.On("GetPlan", "plan-id", testUser).Return((*plan.Plan)(nil), errors.New("not found"))

			w := httptest.NewRecorder()
			setupRouter(repo).ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))

			assert.Equal(t, http.StatusNotFound, w.Code)
			repo.AssertExpectations(t)
			assertNoTodoChanged(t, repo)
		})
	}
}

func TestTodosCannotBeChangedWithoutAUser(t *testing.T) {
	for _, c := range todoChanges {
		t.Run(c.name, func(t *testing.T) {
			repo := &mockRepo{}
			router := gin.New()
			router.Use(gin.Recovery())
			RegisterEndpoints(router, &server.GinContextToPlainContextFactory{}, repo)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))

			assert.Equal(t, http.StatusUnauthorized, w.Code)
			assertNoTodoChanged(t, repo)
		})
	}
}

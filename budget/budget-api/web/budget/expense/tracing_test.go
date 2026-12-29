package expense

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mrflick72/budget/budget-api/domain/budget/expense"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/logging"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/web/server"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/trace"
)

type savingRepository struct {
	expense.BudgetExpenseRepository
}

func (savingRepository) Save(context.Context, *expense.BudgetExpense) error { return nil }

type contextCapturingPublisher struct {
	expense.BudgetExpenseEventPublisher
	ctx context.Context
}

func (publisher *contextCapturingPublisher) CreateBudgetExpense(ctx context.Context, _ expense.BudgetExpense) error {
	publisher.ctx = ctx
	return nil
}

// The span otelgin puts in the request's context must reach the event
// publisher, or the event starts a trace of its own (#89).
func TestCreateHandsTheRequestSpanToTheEventPublisher(t *testing.T) {
	requestSpan := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2}, TraceFlags: trace.FlagsSampled,
	})
	publisher := &contextCapturingPublisher{}
	userName := "USER"

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(trace.ContextWithSpanContext(c.Request.Context(), requestSpan))
		c.Set("user", security.User{UserName: &userName})
	})
	RegisterExpenseEndpoints(router, &server.GinContextToPlainContextFactory{}, &expense.BudgetExpenseActionsFacade{
		CreateBudgetExpenseAction: &expense.CreateBudgetExpense{
			Repository:     savingRepository{},
			EventPublisher: publisher,
			Logger:         logging.GetLoggerInstanceForComponentByTypeName("tracing-test"),
		},
	})

	request := httptest.NewRequest(http.MethodPost, "/api/budget/expense",
		strings.NewReader(`{"date":"01/01/2018","amount":"100.00","note":"","tags":[]}`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	assert.Equal(t, http.StatusCreated, response.Code)
	assert.Equal(t, requestSpan, trace.SpanContextFromContext(publisher.ctx))
}

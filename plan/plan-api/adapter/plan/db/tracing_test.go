//go:build test

package db

import (
	"context"
	"fmt"
	"testing"

	"github.com/mrflick72/onlyone-portal/plan/plan-service/domain/plan"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/internal/test"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/pkg/clock"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/pkg/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

// aRequest starts the span a web request would have, and returns its context
// with the recorder of every span that ends from then on.
func aRequest(t *testing.T) (context.Context, trace.Span, *tracetest.SpanRecorder) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	ctx, span := provider.Tracer("test").Start(t.Context(), "request")
	return ctx, span, recorder
}

func statementsOf(spans []sdktrace.ReadOnlySpan) []string {
	statements := make([]string, 0)
	for _, span := range spans {
		for _, attribute := range span.Attributes() {
			if attribute.Key == "db.statement" {
				statements = append(statements, attribute.Value.AsString())
			}
		}
	}
	return statements
}

func assertNothingRecorded(t *testing.T, spans []sdktrace.ReadOnlySpan, secrets ...string) {
	for _, span := range spans {
		recorded := fmt.Sprint(span.Name(), span.Attributes(), span.Events(), span.Status())
		for _, secret := range secrets {
			assert.NotContains(t, recorded, secret)
		}
	}
}

func TestEveryStatementIsAChildSpanOfTheRequestWithoutParameterValues(t *testing.T) {
	traced := PlanPostgresRepository{ConnectionString: test.TestDSN, Traced: true}
	ctx, request, recorder := aRequest(t)

	const user, title, content = "secret-user", "secret-title", "secret-content"
	planId, err := traced.CreateNewPlan(ctx, plan.Plan{UserName: user, Title: title, Date: clock.ToDay()})
	require.NoError(t, err)
	todo := test.ANewTodoWith(content)
	require.NoError(t, traced.AddTodo(ctx, planId, todo))
	require.NoError(t, traced.UpdateTodo(ctx, planId, todo))
	require.NoError(t, traced.UpdateTodoStatus(ctx, planId, todo.Id, plan.StatusInProgress))
	_, err = traced.GetPlan(ctx, planId, user)
	require.NoError(t, err)
	_, err = traced.GetAllPlanBy(ctx, user)
	require.NoError(t, err)
	require.NoError(t, traced.RemoveTodo(ctx, planId, todo.Id))
	require.NoError(t, traced.DeletePlan(ctx, planId, user))
	_, err = traced.PurgeUser(ctx, user)
	require.NoError(t, err)

	spans := recorder.Ended()
	assert.Equal(t, []string{
		"INSERT INTO plan (id, user_name, title, date) VALUES ($1, $2, $3, $4)",
		"INSERT INTO todo (id, plan_id, user_name, date, content, status) VALUES ($1, $2, $3, $4, $5, $6)",
		"UPDATE todo SET content = $1, date = $2 WHERE id = $3 AND plan_id = $4",
		"UPDATE todo SET status = $1 WHERE id = $2 AND plan_id = $3",
		"SELECT id, user_name, title, date FROM plan WHERE id = $1 AND user_name = $2",
		"SELECT id, user_name, date, content, status FROM todo WHERE plan_id = $1",
		"SELECT id, user_name, title, date FROM plan WHERE user_name = $1",
		"SELECT id, user_name, date, content, status FROM todo WHERE plan_id = $1",
		"DELETE FROM todo WHERE id = $1 AND plan_id=$2",
		"DELETE FROM plan WHERE id = $1 AND user_name = $2",
		"DELETE FROM plan WHERE user_name = $1",
	}, statementsOf(spans))
	assert.Len(t, spans, 11, "one span for each statement and no other")
	for _, span := range spans {
		assert.Equal(t, request.SpanContext().TraceID(), span.SpanContext().TraceID())
		assert.Equal(t, request.SpanContext().SpanID(), span.Parent().SpanID())
		assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	}
	assertNothingRecorded(t, spans, user, title, content, planId, todo.Id, "IN_PROGRESS", "password", test.TestDSN)
}

func TestNoSpanWhenTheRepositoryIsNotTraced(t *testing.T) {
	ctx, _, recorder := aRequest(t)

	_, err := repo.GetAllPlanBy(ctx, "unknown-user")

	require.NoError(t, err)
	assert.Empty(t, recorder.Ended())
}

func TestAFailedStatementMarksItsSpanWithoutParameterValues(t *testing.T) {
	traced := PlanPostgresRepository{ConnectionString: test.TestDSN, Traced: true}
	ctx, _, recorder := aRequest(t)

	err := traced.AddTodo(ctx, "secret-missing-plan", test.ANewTodoWith("secret-content"))

	require.Error(t, err)
	spans := recorder.Ended()
	require.Len(t, spans, 1)
	assert.Equal(t, codes.Error, spans[0].Status().Code)
	assertNothingRecorded(t, spans, "secret-missing-plan", "secret-content")
}

// Postgres quotes the offending value in the messages of its data exceptions.
func TestAnErrorMessageThatQuotesAParameterIsNotRecorded(t *testing.T) {
	ctx, _, recorder := aRequest(t)
	conn, err := database.GetDatabaseConnectionFor(test.TestDSN, true)
	require.NoError(t, err)
	defer conn.Close()
	query, err := conn.PrepareContext(ctx, "SELECT $1::text::int")
	require.NoError(t, err)
	defer query.Close()

	var n int
	err = query.QueryRowContext(ctx, "secret-value").Scan(&n)

	require.ErrorContains(t, err, "secret-value")
	spans := recorder.Ended()
	require.Len(t, spans, 1)
	assertNothingRecorded(t, spans, "secret-value")
}

func TestACancelledRequestDoesNotInterruptItsStatements(t *testing.T) {
	for _, traced := range []bool{false, true} {
		t.Run(fmt.Sprintf("traced=%t", traced), func(t *testing.T) {
			repository := PlanPostgresRepository{ConnectionString: test.TestDSN, Traced: traced}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			aPlan := test.ANewPlan()
			planId, err := repository.CreateNewPlan(ctx, aPlan)
			require.NoError(t, err)

			_, err = repository.GetPlan(ctx, planId, aPlan.UserName)
			assert.NoError(t, err)
		})
	}
}

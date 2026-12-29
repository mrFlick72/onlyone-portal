//go:build test

package db

import (
	"testing"

	"github.com/mrflick72/onlyone-portal/plan/plan-service/domain/plan"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/internal/test"
	"github.com/mrflick72/onlyone-portal/plan/plan-service/pkg/clock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveATodo(t *testing.T) {
	aPlan := test.ANewPlan()
	planId, err := repo.CreateNewPlan(t.Context(), aPlan)
	require.NoError(t, err)

	aTodo := test.ANewTodoWith("A Content")
	require.NoError(t, repo.AddTodo(t.Context(), planId, aTodo))

	anotherTodo := test.ANewTodoWith("Another Content")
	require.NoError(t, repo.AddTodo(t.Context(), planId, anotherTodo))

	require.NoError(t, repo.RemoveTodo(t.Context(), planId, anotherTodo.Id))

	actual, err := repo.GetPlan(t.Context(), planId, aPlan.UserName)
	require.NoError(t, err)
	assert.Equal(t, plan.Plan{
		Id:       planId,
		UserName: aPlan.UserName,
		Title:    aPlan.Title,
		Date:     clock.ToDay(),
		Todos:    []*plan.Todo{&aTodo},
	}, *actual)
}

//go:build test

package db

import (
	"database/sql"
	"testing"

	"github.com/mrflick72/onlyone-portal/plan/plan-service/internal/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPurgeUser(t *testing.T) {
	aliceIds := make([]string, 0)
	for i := 0; i < 2; i++ {
		p := test.ANewPlan()
		p.UserName = "alice"
		id, err := repo.CreateNewPlan(t.Context(), p)
		require.NoError(t, err)
		require.NoError(t, repo.AddTodo(t.Context(), id, test.ANewTodoWith("alice todo")))
		aliceIds = append(aliceIds, id)
	}
	bobPlan := test.ANewPlan()
	bobPlan.UserName = "bob"
	bobId, err := repo.CreateNewPlan(t.Context(), bobPlan)
	require.NoError(t, err)
	require.NoError(t, repo.AddTodo(t.Context(), bobId, test.ANewTodoWith("bob todo")))

	purged, err := repo.PurgeUser(t.Context(), "alice")

	require.NoError(t, err)
	assert.Equal(t, 2, purged)
	alicePlans, err := repo.GetAllPlanBy(t.Context(), "alice")
	require.NoError(t, err)
	assert.Empty(t, alicePlans)

	conn, err := sql.Open("postgres", test.TestDSN)
	require.NoError(t, err)
	defer conn.Close()
	for _, id := range aliceIds {
		var n int
		require.NoError(t, conn.QueryRow("SELECT count(*) FROM todo WHERE plan_id = $1", id).Scan(&n))
		assert.Equal(t, 0, n)
	}

	_, err = repo.GetPlan(t.Context(), bobId, "bob")
	assert.NoError(t, err)
}

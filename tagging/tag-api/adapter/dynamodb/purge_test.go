package dynamodb

import (
	"context"
	"testing"

	"github.com/mrFlick72/onlyone-portal/tagging/tag-api/domain"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
)

func contextFor(userName string) context.Context {
	name := security.UserName(userName)
	return context.WithValue(context.Background(), "user", security.User{UserName: &name})
}

func TestPurgeUser(t *testing.T) {
	repo := newTagDynamoDBRepository()
	alice, bob := contextFor("alice"), contextFor("bob")

	for _, tag := range []domain.Tag{
		{Key: "a1", Value: "v", Scope: "expense"},
		{Key: "a2", Value: "v", Scope: "expense"},
		{Key: "a3", Value: "v", Scope: "revenue"},
	} {
		if err := repo.SaveTag(alice, &tag); err != nil {
			t.Fatalf("save alice tag: %v", err)
		}
	}
	if err := repo.SaveTag(bob, &domain.Tag{Key: "b1", Value: "v", Scope: "expense"}); err != nil {
		t.Fatalf("save bob tag: %v", err)
	}

	deleted, err := repo.PurgeUser(context.Background(), "alice")
	if err != nil {
		t.Fatalf("PurgeUser: %v", err)
	}
	if deleted != 3 {
		t.Fatalf("expected 3 deleted, got %d", deleted)
	}

	for _, scope := range []string{"expense", "revenue"} {
		tags, err := repo.FindAllTags(alice, scope)
		if err != nil {
			t.Fatalf("find alice %s: %v", scope, err)
		}
		if len(tags) != 0 {
			t.Fatalf("expected no alice %s tags, got %v", scope, tags)
		}
	}
	tags, err := repo.FindAllTags(bob, "expense")
	if err != nil || len(tags) != 1 {
		t.Fatalf("expected bob's tag to remain, got %v (err %v)", tags, err)
	}
}

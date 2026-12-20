package purge

import (
	"context"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const testTable = "Purge_Test_Table"

func newTestClient(t *testing.T) *dynamodb.Client {
	t.Helper()
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("xxx", "xxx", "xxx")),
		config.WithRegion("eu-central-1"),
		config.WithBaseEndpoint("http://localhost:4566"),
	)
	if err != nil {
		t.Fatalf("load aws config: %v", err)
	}
	return dynamodb.NewFromConfig(cfg)
}

func recreateTable(t *testing.T, c *dynamodb.Client) {
	t.Helper()
	ctx := context.Background()
	_, _ = c.DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String(testTable)})
	_, err := c.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(testTable),
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("pk"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("rk"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("pk"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("rk"), KeyType: types.KeyTypeRange},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	if err != nil {
		t.Fatalf("create table: %v", err)
	}
	t.Cleanup(func() {
		_, _ = c.DeleteTable(context.Background(), &dynamodb.DeleteTableInput{TableName: aws.String(testTable)})
	})
}

func putItems(t *testing.T, c *dynamodb.Client, user string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		_, err := c.PutItem(context.Background(), &dynamodb.PutItemInput{
			TableName: aws.String(testTable),
			Item: map[string]types.AttributeValue{
				"pk":        &types.AttributeValueMemberS{Value: fmt.Sprintf("%s-%d", user, i)},
				"rk":        &types.AttributeValueMemberS{Value: "r"},
				"user_name": &types.AttributeValueMemberS{Value: user},
			},
		})
		if err != nil {
			t.Fatalf("put item: %v", err)
		}
	}
}

func TestDeleteUserItemsDeletesOnlyThatUser(t *testing.T) {
	c := newTestClient(t)
	recreateTable(t, c)
	putItems(t, c, "alice", 60)
	putItems(t, c, "bob", 3)

	deleted, err := DeleteUserItems(context.Background(), c, testTable, "alice")
	if err != nil {
		t.Fatalf("DeleteUserItems: %v", err)
	}
	if deleted != 60 {
		t.Fatalf("deleted = %d, want 60", deleted)
	}

	out, err := c.Scan(context.Background(), &dynamodb.ScanInput{TableName: aws.String(testTable)})
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(out.Items) != 3 {
		t.Fatalf("remaining items = %d, want 3", len(out.Items))
	}
	for _, item := range out.Items {
		if u := item["user_name"].(*types.AttributeValueMemberS).Value; u != "bob" {
			t.Fatalf("unexpected remaining user %q", u)
		}
	}
}

func TestDeleteUserItemsEmptyTable(t *testing.T) {
	c := newTestClient(t)
	recreateTable(t, c)

	deleted, err := DeleteUserItems(context.Background(), c, testTable, "alice")
	if err != nil || deleted != 0 {
		t.Fatalf("DeleteUserItems = %d, %v; want 0, nil", deleted, err)
	}
}

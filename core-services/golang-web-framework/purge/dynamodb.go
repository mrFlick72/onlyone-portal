package purge

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	batchWriteLimit  = 25
	maxBatchAttempts = 10
)

// DeleteUserItems deletes every item of table whose user_name attribute equals
// userName and returns how many were deleted. Items of other users are never
// touched.
func DeleteUserItems(ctx context.Context, client *dynamodb.Client, table string, userName string) (int, error) {
	desc, err := client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(table)})
	if err != nil {
		return 0, fmt.Errorf("describe table %s: %w", table, err)
	}
	keyNames := make([]string, 0, len(desc.Table.KeySchema))
	for _, k := range desc.Table.KeySchema {
		keyNames = append(keyNames, aws.ToString(k.AttributeName))
	}

	deleted := 0
	var pending []types.WriteRequest
	flush := func(all bool) error {
		for len(pending) >= batchWriteLimit || (all && len(pending) > 0) {
			n := min(batchWriteLimit, len(pending))
			if err := batchDelete(ctx, client, table, pending[:n]); err != nil {
				return err
			}
			deleted += n
			pending = pending[n:]
		}
		return nil
	}

	pager := dynamodb.NewScanPaginator(client, &dynamodb.ScanInput{
		TableName:                aws.String(table),
		FilterExpression:         aws.String("#u = :u"),
		ExpressionAttributeNames: map[string]string{"#u": "user_name"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":u": &types.AttributeValueMemberS{Value: userName},
		},
	})
	for pager.HasMorePages() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return deleted, fmt.Errorf("scan table %s: %w", table, err)
		}
		for _, item := range page.Items {
			key := make(map[string]types.AttributeValue, len(keyNames))
			for _, name := range keyNames {
				key[name] = item[name]
			}
			pending = append(pending, types.WriteRequest{DeleteRequest: &types.DeleteRequest{Key: key}})
		}
		if err := flush(false); err != nil {
			return deleted, err
		}
	}
	if err := flush(true); err != nil {
		return deleted, err
	}
	return deleted, nil
}

// batchDelete sends one BatchWriteItem and retries UnprocessedItems until
// every request is applied.
func batchDelete(ctx context.Context, client *dynamodb.Client, table string, requests []types.WriteRequest) error {
	todo := map[string][]types.WriteRequest{table: requests}
	for attempt := 0; len(todo) > 0; attempt++ {
		if attempt >= maxBatchAttempts {
			return fmt.Errorf("batch delete on %s: unprocessed items remain after %d attempts", table, maxBatchAttempts)
		}
		out, err := client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{RequestItems: todo})
		if err != nil {
			return fmt.Errorf("batch delete on %s: %w", table, err)
		}
		todo = out.UnprocessedItems
	}
	return nil
}

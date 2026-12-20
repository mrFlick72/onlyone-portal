//go:build test

package config

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	aws_s3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	attachmentadapter "github.com/mrflick72/budget/budget-api/adapter/budget/attachment"
	attachmentdynamo "github.com/mrflick72/budget/budget-api/adapter/budget/attachment/dynamodb"
	attachments3 "github.com/mrflick72/budget/budget-api/adapter/budget/attachment/s3"
	expensedynamo "github.com/mrflick72/budget/budget-api/adapter/budget/expense/dynamodb"
	revenuedynamo "github.com/mrflick72/budget/budget-api/adapter/budget/revenue/dynamodb"
	scheduledexpensedynamo "github.com/mrflick72/budget/budget-api/adapter/budget/scheduledexpense/dynamodb"
	"github.com/mrflick72/budget/budget-api/domain/budget/attachment"
	"github.com/mrflick72/budget/budget-api/domain/budget/expense"
	"github.com/mrflick72/budget/budget-api/domain/budget/revenue"
	"github.com/mrflick72/budget/budget-api/domain/budget/scheduledexpense"
	"github.com/mrflick72/budget/budget-api/domain/tags"
	"github.com/mrflick72/budget/budget-api/internal/testutils"
	"github.com/mrflick72/budget/budget-api/internal/testutils/awsfixture"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
)

func createTable(t *testing.T, ctx context.Context, client *dynamodb.Client, name, hash, rangeKey string) {
	t.Helper()
	_, _ = client.DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String(name)})
	_, err := client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(name),
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String(hash), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String(rangeKey), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String(hash), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String(rangeKey), KeyType: types.KeyTypeRange},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	if err != nil {
		t.Fatalf("create table %s: %v", name, err)
	}
	t.Cleanup(func() {
		_, _ = client.DeleteTable(context.Background(), &dynamodb.DeleteTableInput{TableName: aws.String(name)})
	})
}

func countItems(t *testing.T, ctx context.Context, client *dynamodb.Client, table, userName string) int {
	t.Helper()
	out, err := client.Scan(ctx, &dynamodb.ScanInput{
		TableName:                 aws.String(table),
		FilterExpression:          aws.String("user_name = :u"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":u": &types.AttributeValueMemberS{Value: userName}},
	})
	if err != nil {
		t.Fatalf("scan %s: %v", table, err)
	}
	return int(out.Count)
}

func objectExists(ctx context.Context, client *aws_s3.Client, bucket, key string) bool {
	_, err := client.HeadObject(ctx, &aws_s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	return err == nil
}

func TestPurgeUser(t *testing.T) {
	ctx := context.Background()
	ddb := awsfixture.NewLocalDynamoDBClient()
	s3Client := awsfixture.NewLocalS3Client()

	suffix := uuid.New().String()[:8]
	expenseTable := "PURGE_EXPENSE_" + suffix
	revenueTable := "PURGE_REVENUE_" + suffix
	scheduledTable := "PURGE_SCHEDULED_" + suffix
	attachmentTable := "PURGE_ATTACHMENT_" + suffix
	bucket := "purge-attachment-" + suffix

	createTable(t, ctx, ddb, expenseTable, "pk", "range_key")
	createTable(t, ctx, ddb, revenueTable, "pk", "range_key")
	createTable(t, ctx, ddb, scheduledTable, "user_name", "id")
	_ = awsfixture.TeardownTable(ctx, ddb, attachmentTable)
	if err := awsfixture.SetupAttachmentTable(ctx, ddb, attachmentTable); err != nil {
		t.Fatalf("attachment table: %v", err)
	}
	t.Cleanup(func() { _ = awsfixture.TeardownTable(context.Background(), ddb, attachmentTable) })
	if err := awsfixture.SetupBucket(ctx, s3Client, bucket); err != nil {
		t.Fatalf("bucket: %v", err)
	}
	t.Cleanup(func() { _ = awsfixture.TeardownBucket(context.Background(), s3Client, bucket) })

	unusedTags := new(tags.SearchTagRepositoryMock)
	expenseRepo := expensedynamo.NewDynamoDbBudgetExpenseRepository(expenseTable, ddb,
		&expensedynamo.DynamoDbBudgetExpenseIdProvider{SaltGenerator: func() string { return uuid.New().String() }},
		unusedTags, expense.NewEventBus(), false)
	revenueRepo := revenuedynamo.NewDynamoDbRevenueRepository(revenueTable, ddb,
		&revenuedynamo.DynamoDbRevenueIdProvider{SaltGenerator: func() string { return uuid.New().String() }}, unusedTags)
	scheduledRepo := scheduledexpensedynamo.NewDynamoDbScheduledExpenseRepository(scheduledTable, ddb,
		&scheduledexpensedynamo.DynamoDbScheduledExpenseIdProvider{UuidGenerator: func() string { return uuid.New().String() }}, unusedTags)
	attachmentIdProvider := &attachmentdynamo.DynamoDbAttachmentIdProvider{UuidGenerator: func() string { return uuid.New().String() }}
	attachmentRepo := attachmentadapter.NewAwsCompositeAttachmentRepository(
		attachmentIdProvider,
		attachmentdynamo.NewDynamoDbAttachmentMetadataRepository(attachmentTable, ddb, attachmentIdProvider),
		attachments3.NewS3AttachmentContentRepository(bucket, s3Client),
	)

	attachmentObjectKeys := map[string]string{}
	seed := func(user string, months ...string) {
		userCtx := testutils.NewStubbedContextWith(security.UserName(user))
		var firstExpenseId string
		for _, m := range months {
			e := &expense.BudgetExpense{UserName: user, Date: testutils.SafeDateFor(m), Amount: testutils.SafeMoneyFor("10.00"), Note: "n"}
			if err := expenseRepo.Save(userCtx, e); err != nil {
				t.Fatalf("save expense: %v", err)
			}
			if firstExpenseId == "" {
				firstExpenseId = e.Id
			}
		}
		if err := revenueRepo.Save(userCtx, &revenue.Revenue{UserName: user, Date: testutils.SafeDateFor("05/03/2024"), Amount: testutils.SafeMoneyFor("100.00"), Note: "r"}); err != nil {
			t.Fatalf("save revenue: %v", err)
		}
		if err := scheduledRepo.Save(userCtx, &scheduledexpense.ScheduledExpense{
			UserName: user, Description: "rent", Amount: testutils.SafeMoneyFor("500.00"), Day: 1, Status: scheduledexpense.StatusActive,
		}); err != nil {
			t.Fatalf("save scheduled expense: %v", err)
		}
		att := &attachment.Attachment{
			AttachmentMetadata: attachment.AttachmentMetadata{
				BudgetId: firstExpenseId, BudgetType: "expense", Date: testutils.SafeDateFor(months[0]),
				Owner: user, FineName: "receipt.pdf", ContentType: "application/pdf",
			},
			Content: []byte("bytes-of-" + user),
		}
		if err := attachmentRepo.SaveAttachment(userCtx, att); err != nil {
			t.Fatalf("save attachment: %v", err)
		}
		attachmentObjectKeys[user] = att.Metadata[attachment.MetadataKeyObjectKey]
	}
	seed("alice", "10/01/2024", "10/02/2024")
	seed("bob", "10/01/2024", "10/02/2024")

	if !objectExists(ctx, s3Client, bucket, attachmentObjectKeys["alice"]) {
		t.Fatalf("precondition: alice object should exist")
	}

	stores := purgeStores{
		dynamoClient:          ddb,
		scheduledExpenseTable: scheduledTable,
		attachmentTable:       attachmentTable,
		expenseTable:          expenseTable,
		revenueTable:          revenueTable,
		attachments:           attachmentRepo,
	}
	report, err := stores.purgeUser(ctx, "alice")
	if err != nil {
		t.Fatalf("purge: %v", err)
	}

	want := PurgeReport{ScheduledExpenses: 1, Attachments: 1, Expenses: 2, Revenues: 1}
	if report != want {
		t.Errorf("report = %+v, want %+v", report, want)
	}
	for _, table := range []string{scheduledTable, attachmentTable, expenseTable, revenueTable} {
		if n := countItems(t, ctx, ddb, table, "alice"); n != 0 {
			t.Errorf("table %s still holds %d alice items", table, n)
		}
		wantBob := 1
		if table == expenseTable {
			wantBob = 2
		}
		if n := countItems(t, ctx, ddb, table, "bob"); n != wantBob {
			t.Errorf("table %s holds %d bob items, want %d", table, n, wantBob)
		}
	}
	if objectExists(ctx, s3Client, bucket, attachmentObjectKeys["alice"]) {
		t.Errorf("alice's attachment object survived the purge")
	}
	if !objectExists(ctx, s3Client, bucket, attachmentObjectKeys["bob"]) {
		t.Errorf("bob's attachment object was deleted")
	}

	// A second purge is a no-op.
	again, err := stores.purgeUser(ctx, "alice")
	if err != nil || again != (PurgeReport{}) {
		t.Errorf("second purge = %+v, %v; want zero report, nil", again, err)
	}
}

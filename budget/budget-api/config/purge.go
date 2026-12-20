package config

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	aws_config "github.com/aws/aws-sdk-go-v2/config"
	aws_dynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/mrflick72/budget/budget-api/domain/budget/attachment"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/awsclient"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/purge"
)

// PurgeReport counts what PurgeUser removed, per kind of data.
type PurgeReport struct {
	ScheduledExpenses int
	Attachments       int
	Expenses          int
	Revenues          int
}

// purgeStores holds the storage a purge operates on. Every budget-api table
// writes the owner in a user_name attribute, which is what the purge filters on.
type purgeStores struct {
	dynamoClient          *aws_dynamodb.Client
	scheduledExpenseTable string
	attachmentTable       string
	expenseTable          string
	revenueTable          string
	attachments           attachment.AttachmentRepository
}

// PurgeUser deletes every scheduled expense, attachment (metadata and S3
// object), expense and revenue owned by userName, using the tables and bucket
// from the configuration file. Callers must guard against non-local endpoints.
func PurgeUser(ctx context.Context, userName string) (PurgeReport, error) {
	cfg, err := awsclient.LoadDefaultConfig(ctx, aws_config.WithRegion("eu-central-1"))
	if err != nil {
		return PurgeReport{}, fmt.Errorf("unable to load SDK config: %w", err)
	}
	stores := purgeStores{
		dynamoClient:          aws_dynamodb.NewFromConfig(cfg),
		scheduledExpenseTable: configurationManager.GetConfigFor("budget-api.dynamo-db.scheduled-expense.table-name"),
		attachmentTable:       configurationManager.GetConfigFor("budget-api.dynamo-db.attachment-metadata.table-name"),
		expenseTable:          configurationManager.GetConfigFor("budget-api.dynamo-db.budget-expense.table-name"),
		revenueTable:          configurationManager.GetConfigFor("budget-api.dynamo-db.revenue.table-name"),
		attachments:           NewAttachmentRepository(),
	}
	return stores.purgeUser(ctx, userName)
}

// purgeUser runs scheduled expenses first so the scheduled-expense job cannot
// create a fresh expense for the user while the purge is running.
func (s purgeStores) purgeUser(ctx context.Context, userName string) (PurgeReport, error) {
	var report PurgeReport
	var err error

	if report.ScheduledExpenses, err = purge.DeleteUserItems(ctx, s.dynamoClient, s.scheduledExpenseTable, userName); err != nil {
		return report, fmt.Errorf("purge scheduled expenses: %w", err)
	}
	if report.Attachments, err = s.purgeAttachments(ctx, userName); err != nil {
		return report, fmt.Errorf("purge attachments: %w", err)
	}
	if report.Expenses, err = purge.DeleteUserItems(ctx, s.dynamoClient, s.expenseTable, userName); err != nil {
		return report, fmt.Errorf("purge expenses: %w", err)
	}
	if report.Revenues, err = purge.DeleteUserItems(ctx, s.dynamoClient, s.revenueTable, userName); err != nil {
		return report, fmt.Errorf("purge revenues: %w", err)
	}
	return report, nil
}

// purgeAttachments deletes each of the user's attachments through the
// attachment repository, which removes the metadata row and the S3 object.
func (s purgeStores) purgeAttachments(ctx context.Context, userName string) (int, error) {
	var ids []string
	pager := aws_dynamodb.NewScanPaginator(s.dynamoClient, &aws_dynamodb.ScanInput{
		TableName:                aws.String(s.attachmentTable),
		FilterExpression:         aws.String("#u = :u"),
		ExpressionAttributeNames: map[string]string{"#u": "user_name"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":u": &types.AttributeValueMemberS{Value: userName},
		},
	})
	for pager.HasMorePages() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return 0, fmt.Errorf("scan table %s: %w", s.attachmentTable, err)
		}
		for _, item := range page.Items {
			if id, ok := item["attachment_id"].(*types.AttributeValueMemberS); ok {
				ids = append(ids, id.Value)
			}
		}
	}

	// The repository resolves the owner from the context, as it does per request.
	ownerCtx := context.WithValue(ctx, "user", security.User{UserName: &userName})
	deleted := 0
	for _, id := range ids {
		if err := s.attachments.DeleteAttachment(ownerCtx, id); err != nil {
			return deleted, fmt.Errorf("delete attachment %s: %w", id, err)
		}
		deleted++
	}
	return deleted, nil
}

// Command purge deletes all tags of the user named by PURGE_USER_NAME from the
// configured (local/QA) DynamoDB table. It is configured like the server via
// CONFIG_FILE_LOCATION and refuses to run against non-local endpoints.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mrFlick72/onlyone-portal/tagging/tag-api/adapter/dynamodb"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/config"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/purge"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	userName, err := purge.RequireUserName()
	if err != nil {
		return err
	}
	endpoint := config.GetConfigurationManagerInstance().GetConfigFor("aws.endpoint.dynamodb")
	if err := purge.GuardLocalEndpoints(endpoint); err != nil {
		return err
	}
	deleted, err := dynamodb.NewTagDynamoDBRepository().PurgeUser(context.Background(), userName)
	if err != nil {
		return err
	}
	fmt.Printf("tag-api purged %d items for %s\n", deleted, userName)
	return nil
}

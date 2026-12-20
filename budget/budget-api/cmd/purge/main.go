// Command purge deletes all expenses, revenues, scheduled expenses and
// attachments of the user named by PURGE_USER_NAME from the configured
// (local/QA) storage. It is configured like the server via CONFIG_FILE_LOCATION
// and refuses to run against non-local endpoints.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mrflick72/budget/budget-api/config"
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
	if err := guardEndpointEnv(os.Getenv); err != nil {
		return err
	}
	report, err := config.PurgeUser(context.Background(), userName)
	if err != nil {
		return err
	}
	fmt.Printf("budget-api purged %d scheduled expenses, %d attachments, %d expenses, %d revenues for %s\n",
		report.ScheduledExpenses, report.Attachments, report.Expenses, report.Revenues, userName)
	return nil
}

// overridingEndpointEnv lists the AWS SDK settings that would take DynamoDB
// somewhere other than the guarded AWS_ENDPOINT_URL.
var overridingEndpointEnv = []string{"AWS_ENDPOINT_URL_DYNAMODB", "AWS_IGNORE_CONFIGURED_ENDPOINT_URLS"}

// guardEndpointEnv refuses unless the endpoints the AWS SDK will use are local:
// AWS_ENDPOINT_URL (DynamoDB) and AWS_ENDPOINT_URL_S3 must be local, and no
// setting may override or ignore them.
func guardEndpointEnv(getenv func(string) string) error {
	for _, name := range overridingEndpointEnv {
		if getenv(name) != "" {
			return fmt.Errorf("purge refused: %s is set and would bypass the endpoint guard", name)
		}
	}
	return purge.GuardLocalEndpoints(getenv("AWS_ENDPOINT_URL"), getenv("AWS_ENDPOINT_URL_S3"))
}

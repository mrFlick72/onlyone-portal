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
	if err := purge.GuardLocalEndpoints(os.Getenv("AWS_ENDPOINT_URL"), os.Getenv("AWS_ENDPOINT_URL_S3")); err != nil {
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

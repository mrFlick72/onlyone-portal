// Command purge deletes all plans (and their todos) of the user named by
// PURGE_USER_NAME from the configured (local/QA) Postgres database. It is
// configured like the server via CONFIG_FILE_LOCATION and refuses to run
// against non-local endpoints.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/config"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/purge"
	planConfig "github.com/mrflick72/onlyone-portal/plan/plan-service/config"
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
	host := config.GetConfigurationManagerInstance().GetConfigFor("database.url")
	if err := purge.GuardLocalEndpoints(host); err != nil {
		return err
	}
	deleted, err := planConfig.NewPlanRepository(planConfig.NewPostgresDSN()).PurgeUser(context.Background(), userName)
	if err != nil {
		return err
	}
	fmt.Printf("plan-api purged %d plans for %s\n", deleted, userName)
	return nil
}

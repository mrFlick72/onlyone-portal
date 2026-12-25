package main

import (
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/web/server"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/config"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/web/pdf"
)

func main() {
	engine := server.WebServerProvisioner{}
	ginEngine := engine.ConfigureEngine()

	pdf.RegisterEndpoints(ginEngine, config.NewMergeService(), config.NewLimits())

	engine.StartEngine()
}

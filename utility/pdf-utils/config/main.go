package config

import (
	"strconv"

	frameworkConfig "github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/config"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/adapter/pdf/ghostscript"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/domain/pdf"
	web "github.com/mrflick72/onlyone-portal/utility/pdf-utils/web/pdf"
)

const (
	defaultMaxUploadMB       = 200
	defaultMaxConcurrentJobs = 2
)

// NewMergeService wires the merge use case to the Ghostscript adapter.
// pdf.gs-settings is the default preset for requests that send no valid
// level; pdf.processing-timeout bounds each merge.
func NewMergeService() *pdf.MergeService {
	cm := frameworkConfig.GetConfigurationManagerInstance()
	return pdf.NewMergeService(
		ghostscript.NewMerger(),
		pdf.CompressionLevel(cm.GetConfigFor("pdf.gs-settings")),
		cm.GetConfigDurationFor("pdf.processing-timeout", pdf.DefaultProcessingTimeout),
	)
}

// NewLimits reads the HTTP-side bounds (see web/pdf.Limits).
func NewLimits() web.Limits {
	cm := frameworkConfig.GetConfigurationManagerInstance()
	return web.Limits{
		MaxUploadMB:       positiveIntOr(cm.GetConfigFor("pdf.max-upload-mb"), defaultMaxUploadMB),
		MaxConcurrentJobs: positiveIntOr(cm.GetConfigFor("pdf.max-concurrent-jobs"), defaultMaxConcurrentJobs),
	}
}

func positiveIntOr(value string, def int64) int64 {
	if n, err := strconv.ParseInt(value, 10, 64); err == nil && n > 0 {
		return n
	}
	return def
}

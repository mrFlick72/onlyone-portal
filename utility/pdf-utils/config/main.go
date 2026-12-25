package config

import (
	"strconv"

	frameworkConfig "github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/config"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/pdf"
	web "github.com/mrflick72/onlyone-portal/utility/pdf-utils/web/pdf"
)

const (
	defaultMaxUploadMB       = 200
	defaultMaxConcurrentJobs = 2
)

// NewProcessor builds the PDF processor; pdf.gs-settings is the default
// Ghostscript preset for requests that send no level (ebook when unset).
func NewProcessor() *pdf.Processor {
	cm := frameworkConfig.GetConfigurationManagerInstance()
	return pdf.NewProcessor(cm.GetConfigFor("pdf.gs-settings"))
}

// NewLimits reads the bounds on the work one instance accepts from untrusted
// uploads (see web/pdf.Limits).
func NewLimits() web.Limits {
	cm := frameworkConfig.GetConfigurationManagerInstance()
	return web.Limits{
		MaxUploadMB:       positiveIntOr(cm.GetConfigFor("pdf.max-upload-mb"), defaultMaxUploadMB),
		MaxConcurrentJobs: positiveIntOr(cm.GetConfigFor("pdf.max-concurrent-jobs"), defaultMaxConcurrentJobs),
		ProcessingTimeout: cm.GetConfigDurationFor("pdf.processing-timeout", web.DefaultProcessingTimeout),
	}
}

func positiveIntOr(value string, def int64) int64 {
	if n, err := strconv.ParseInt(value, 10, 64); err == nil && n > 0 {
		return n
	}
	return def
}

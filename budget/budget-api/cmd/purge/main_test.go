package main

import "testing"

func TestGuardEndpointEnv(t *testing.T) {
	local := map[string]string{
		"AWS_ENDPOINT_URL":    "http://localhost:4566",
		"AWS_ENDPOINT_URL_S3": "http://s3.localhost.localstack.cloud:4566",
	}
	with := func(name, value string) map[string]string {
		env := map[string]string{name: value}
		for k, v := range local {
			if k != name {
				env[k] = v
			}
		}
		return env
	}

	tests := []struct {
		name    string
		env     map[string]string
		wantErr bool
	}{
		{"local endpoints", local, false},
		{"remote dynamodb override", with("AWS_ENDPOINT_URL_DYNAMODB", "https://dynamodb.eu-central-1.amazonaws.com"), true},
		{"local dynamodb override is refused too", with("AWS_ENDPOINT_URL_DYNAMODB", "http://localhost:4566"), true},
		{"configured endpoints ignored", with("AWS_IGNORE_CONFIGURED_ENDPOINT_URLS", "true"), true},
		{"remote endpoint", with("AWS_ENDPOINT_URL", "https://dynamodb.eu-central-1.amazonaws.com"), true},
		{"remote s3 endpoint", with("AWS_ENDPOINT_URL_S3", "https://s3.eu-central-1.amazonaws.com"), true},
		{"no endpoint", with("AWS_ENDPOINT_URL", ""), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := guardEndpointEnv(func(name string) string { return tt.env[name] })
			if (err != nil) != tt.wantErr {
				t.Fatalf("guardEndpointEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

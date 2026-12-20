// Package purge holds the shared helpers behind the per-service `cmd/purge`
// entry points that delete one user's data from QA storage.
package purge

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
)

const userNameEnv = "PURGE_USER_NAME"

// GuardLocalEndpoints returns an error unless every endpoint points at a local
// host (localhost, 127.0.0.1 or *.localhost.localstack.cloud). Endpoints may be
// bare hosts, host:port pairs or full URLs.
func GuardLocalEndpoints(endpoints ...string) error {
	if len(endpoints) == 0 {
		return errors.New("purge refused: no storage endpoints to check")
	}
	for _, endpoint := range endpoints {
		host := endpointHost(endpoint)
		if !isLocalHost(host) {
			return fmt.Errorf("purge refused: endpoint %q is not local", endpoint)
		}
	}
	return nil
}

// RequireUserName reads the user to purge from PURGE_USER_NAME.
func RequireUserName() (string, error) {
	userName := os.Getenv(userNameEnv)
	if userName == "" {
		return "", fmt.Errorf("%s must be set", userNameEnv)
	}
	return userName, nil
}

func endpointHost(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if !strings.Contains(endpoint, "://") {
		endpoint = "//" + endpoint
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

func isLocalHost(host string) bool {
	return host == "localhost" ||
		host == "127.0.0.1" ||
		strings.HasSuffix(host, ".localhost.localstack.cloud")
}

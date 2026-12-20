package purge

import "testing"

func TestGuardLocalEndpoints(t *testing.T) {
	tests := []struct {
		name      string
		endpoints []string
		wantErr   bool
	}{
		{"bare localhost", []string{"localhost"}, false},
		{"localhost url", []string{"http://localhost:4566"}, false},
		{"loopback ip url", []string{"http://127.0.0.1:5432"}, false},
		{"localstack cloud host", []string{"http://s3.localhost.localstack.cloud:4566"}, false},
		{"empty", []string{""}, true},
		{"cluster service", []string{"postgres-postgresql.qa-infra"}, true},
		{"aws endpoint", []string{"https://dynamodb.eu-central-1.amazonaws.com"}, true},
		{"one of two remote", []string{"http://localhost:4566", "postgres-postgresql.qa-infra"}, true},
		{"lookalike suffix", []string{"http://evil-localhost.localstack.cloud"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := GuardLocalEndpoints(tt.endpoints...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GuardLocalEndpoints(%v) error = %v, wantErr %v", tt.endpoints, err, tt.wantErr)
			}
		})
	}
}

func TestRequireUserName(t *testing.T) {
	t.Setenv("PURGE_USER_NAME", "")
	if _, err := RequireUserName(); err == nil {
		t.Fatal("expected error when PURGE_USER_NAME is empty")
	}

	t.Setenv("PURGE_USER_NAME", "alice")
	got, err := RequireUserName()
	if err != nil || got != "alice" {
		t.Fatalf("RequireUserName() = %q, %v; want alice, nil", got, err)
	}
}

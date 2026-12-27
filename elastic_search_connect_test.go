package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gazebo-web/fuel-server/globals"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConnectToElasticSearch checks that the server can start whatever the
// primary ElasticSearch server answers. Bad credentials on an AWS domain get a
// plain text 401, which used to crash the server at startup.
func TestConnectToElasticSearch(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"unauthorized", http.StatusUnauthorized, "Unauthorized", true},
		{"error JSON", http.StatusForbidden, `{"error":{"reason":"no permissions"},"status":403}`, true},
		{"no version", http.StatusOK, `{}`, false},
		{"ok", http.StatusOK, `{"version":{"number":"7.4.2"}}`, false},
	}
	previous := globals.ElasticSearch
	defer func() { globals.ElasticSearch = previous }()

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()

			config := ElasticSearchConfig{Address: server.URL, IsPrimary: true}
			require.NoError(t, globals.Server.Db.Create(&config).Error)
			defer globals.Server.Db.Unscoped().Delete(&config)

			err := connectToElasticSearch(context.Background())
			assert.Equal(t, test.wantErr, err != nil, "error: %v", err)
		})
	}
}

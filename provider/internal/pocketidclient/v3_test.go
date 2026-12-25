// Copyright 2025, axnic.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package pocketidclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV3Fallback(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path)
		switch r.URL.Path {
		case "/api/admin/clients/a":
			_, _ = w.Write([]byte(`{"notes":"n"}`))
		case "/api/users/gone":
			http.Error(w, `{"error":"Record not found"}`, http.StatusNotFound)
		default:
			http.Error(w, `{"error":"API endpoint not found"}`, http.StatusNotFound)
		}
	}))
	defer srv.Close()
	c := New(srv.URL, "k", nil)

	got, err := c.GetOidcClient(context.Background(), "a")
	require.NoError(t, err)
	assert.Equal(t, "n", got.Description)
	assert.Equal(t, []string{"/api/oidc/clients/a", "/api/admin/clients/a"}, seen)

	// A missing resource is not retried on the 3.x route.
	seen = nil
	_, err = c.GetUser(context.Background(), "gone")
	assert.True(t, IsNotFound(err))
	assert.Equal(t, []string{"/api/users/gone"}, seen)
}

func TestV3Path(t *testing.T) {
	for _, tc := range []struct{ method, in, want string }{
		{http.MethodGet, "/api/application-configuration/all", "/api/admin/application-configuration"},
		{http.MethodGet, "/api/application-images/logo", "/api/application-assets/logo"},
		{http.MethodPut, "/api/application-images/logo", "/api/admin/application-assets/logo"},
		{http.MethodGet, "/api/oidc/clients/a/logo", "/api/clients/a/logo"},
		{http.MethodPost, "/api/oidc/clients/a/logo", "/api/admin/clients/a/logo"},
		{http.MethodGet, "/.well-known/openid-configuration", "/.well-known/openid-configuration"},
	} {
		assert.Equal(t, tc.want, v3Path(tc.method, tc.in), "%s %s", tc.method, tc.in)
	}
}

func TestV3AutoCreateSecretRename(t *testing.T) {
	var sent map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&sent))
			return
		}
		_, _ = w.Write([]byte(`[{"key":"autoCreateClientSecret","value":"true"}]`))
	}))
	defer srv.Close()
	c := New(srv.URL, "k", nil)

	values, err := c.GetAppConfig(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "true", values["autoCreateOidcClientSecret"])

	values["autoCreateOidcClientSecret"] = "false"
	require.NoError(t, c.UpdateAppConfig(context.Background(), values))
	assert.Equal(t, "false", sent["autoCreateClientSecret"])
}

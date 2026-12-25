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
	"errors"
	"net/http"
	"strings"
)

// v3Path maps a Pocket-ID 2.x route to its 3.x equivalent, which moved the
// management API under /api/admin and renamed a few resources.
func v3Path(method, path string) string {
	if rest, ok := strings.CutPrefix(path, "/api/application-images/"); ok {
		// Reading the images stays public, except for the default profile picture.
		if method == http.MethodGet && rest != "default-profile-picture" {
			return "/api/application-assets/" + rest
		}
		return "/api/admin/application-assets/" + rest
	}
	if rest, ok := strings.CutPrefix(path, "/api/oidc/clients"); ok {
		if method == http.MethodGet && strings.HasSuffix(rest, "/logo") {
			return "/api/clients" + rest // public in 3.x
		}
		return "/api/admin/clients" + rest
	}
	if path == "/api/application-configuration/all" {
		return "/api/admin/application-configuration"
	}
	if rest, ok := strings.CutPrefix(path, "/api/"); ok {
		return "/api/admin/" + rest
	}
	return path
}

// isUnknownRoute reports whether err is Pocket-ID's answer to a route it does
// not serve, as opposed to a missing resource.
func isUnknownRoute(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound &&
		apiErr.Message == "API endpoint not found"
}

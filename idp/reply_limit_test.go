// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package idp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

func TestProviderRepliesAreLimited(t *testing.T) {
	// valid JSON, but over 1 MB
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"authorization_endpoint": "a", "token_endpoint": "t", "pad": "` + strings.Repeat("x", 1<<20) + `"}`))
	}))
	defer server.Close()

	if _, err := GetOidcDiscovery(server.URL); err == nil {
		t.Error("the whole discovery reply was read")
	}

	provider := &CustomIdProvider{Client: server.Client(), UserInfoURL: server.URL, Config: &oauth2.Config{}}
	if _, err := provider.getClaimsFromUserInfoUrl(&oauth2.Token{}); err == nil {
		t.Error("the whole userinfo reply was read")
	}
}

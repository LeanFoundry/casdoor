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

package routers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLegacyCookies(t *testing.T) {
	for _, tt := range []struct {
		name    string
		cookies map[string]string
		want    map[string]string
	}{
		{"old session", map[string]string{"casdoor_session_id": "a"}, map[string]string{"door_session_id": "a"}},
		{"new session wins", map[string]string{"casdoor_session_id": "a", "door_session_id": "b"}, map[string]string{"door_session_id": "b"}},
		{"old remembered device", map[string]string{"casdoor_mfa_remember": "a"}, map[string]string{"door_mfa_remember": "a", "door_session_id": ""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := map[string]string{}
			handler := RequestPathMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for name := range tt.want {
					if cookie, err := r.Cookie(name); err == nil {
						got[name] = cookie.Value
					}
				}
			}))
			request := httptest.NewRequest(http.MethodGet, "/api/get-account", nil)
			for name, value := range tt.cookies {
				request.AddCookie(&http.Cookie{Name: name, Value: value})
			}
			handler.ServeHTTP(httptest.NewRecorder(), request)
			for name, value := range tt.want {
				if got[name] != value {
					t.Errorf("%s: got %q, want %q", name, got[name], value)
				}
			}
		})
	}
}

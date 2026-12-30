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

package controllers

import (
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestLoginRefusesForeignOrigin(t *testing.T) {
	initTestDb(t)

	addTestApp(t, "lab-a")
	addTestUser(t, &object.User{Owner: "lab-a", Name: "alice"})
	body := `{"type": "login", "application": "app-lab-a", "organization": "lab-a", "username": "alice", "password": "secret"}`
	for _, origin := range []string{"null", "https://evil.example"} {
		response, username := signinRequest(t, "Login", nil, origin, "/api/login", body)
		if username != "" || !strings.Contains(response, `"status": "error"`) {
			t.Errorf("origin %s signed in as %q: %.300s", origin, username, response)
		}
	}

	response, username := signinRequest(t, "Login", nil, "http://example.com", "/api/login", body)
	if username != "lab-a/alice" {
		t.Errorf("a same-host sign-in was refused: %.300s", response)
	}
}

func TestSignupRefusesForeignOrigin(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")

	for name, origin := range map[string]string{"mallory": "null", "eve": "https://evil.example"} {
		body := `{"application": "app-lab-a", "organization": "lab-a", "username": "` + name + `", "password": "secret123", "name": "M"}`
		response, username := signinRequest(t, "Signup", nil, origin, "/api/signup", body)
		if username != "" {
			t.Errorf("origin %s signed in as %q: %.300s", origin, username, response)
		}
	}
}

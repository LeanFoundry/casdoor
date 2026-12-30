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
	"net/http"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestUpdateUserColumnsDoesNotReuseOldElements(t *testing.T) {
	initUserTest(t)
	update := func(columns string, body string) {
		t.Helper()
		response := callApi(t, "UpdateUser", "built-in/admin", http.MethodPost, "/api/update-user?id=org1/me&columns="+columns, body).Body.String()
		if !strings.Contains(response, `"status": "ok"`) {
			t.Fatalf("update-user: %.300s", response)
		}
	}

	update("managedAccounts,properties", `{"owner":"org1","name":"me","managedAccounts":[{"application":"app1","username":"old","password":"secret","signinUrl":"https://old"}],"properties":{"a":"1"}}`)
	update("managedAccounts,properties", `{"owner":"org1","name":"me","managedAccounts":[{"application":"app1","username":"new"}],"properties":{"b":"2"}}`)

	user, err := object.GetUser("org1/me")
	if err != nil {
		t.Fatal(err)
	}
	if len(user.ManagedAccounts) != 1 || user.ManagedAccounts[0].Password != "" || user.ManagedAccounts[0].SigninUrl != "" {
		t.Errorf("managed accounts = %+v, want the new one without the password and URL of the old one", user.ManagedAccounts)
	}
	if len(user.Properties) != 1 || user.Properties["b"] != "2" {
		t.Errorf("properties = %v, want only b", user.Properties)
	}
}

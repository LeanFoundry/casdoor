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
	"encoding/json"
	"net/http"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestUpdateUserRealName(t *testing.T) {
	initUserTest(t)

	for _, query := range []string{"?id=org1/me&columns=realName", "?id=org1/me"} {
		// the account page sends the whole user back
		user, err := object.GetUser("org1/me")
		if err != nil {
			t.Fatal(err)
		}
		user.RealName = query
		body, err := json.Marshal(user)
		if err != nil {
			t.Fatal(err)
		}
		callApi(t, "UpdateUser", "org1/me", http.MethodPost, "/api/update-user"+query, string(body))
		user, err = object.GetUser("org1/me")
		if err != nil {
			t.Fatal(err)
		}
		if user.RealName != query {
			t.Errorf("%s: real name = %q, want the new one", query, user.RealName)
		}
	}
}

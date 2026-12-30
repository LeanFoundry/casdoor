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

func TestProviderWithoutCanSignInDoesNotSignIn(t *testing.T) {
	initTestDb(t)
	item := addFakeProvider(t, "ext-1", "ext@example.com")
	item.CanSignIn = false
	application := addTestApp(t, "lab-a", item)
	user := addTestUser(t, &object.User{Owner: "lab-a", Name: "alice", Custom: "ext-1"})

	for _, method := range []string{"signin", "signup"} {
		response, username := signinRequest(t, "Login", nil, "", "/api/login", providerSigninBody(application, method))
		if username != "" || !strings.Contains(response, "is not enabled for the application") {
			t.Errorf("method %s signed in as %q: %.300s", method, username, response)
		}
	}

	_, err := object.UpdateUser(user.GetId(), &object.User{Owner: "lab-a", Name: "alice"}, []string{"custom"}, false)
	if err != nil {
		t.Fatal(err)
	}
	response, _ := signinRequest(t, "Login", map[string]string{"username": user.GetId()}, "", "/api/login", providerSigninBody(application, "link"))
	if !strings.Contains(response, `"status": "ok"`) {
		t.Errorf("linking must still work: %.300s", response)
	}
}

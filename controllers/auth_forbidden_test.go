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

func TestForbiddenUserGetsNoMfaSetupSession(t *testing.T) {
	initTestDb(t)
	application := addTestApp(t, "lab-a", addFakeProvider(t, "ext-1", "ext@example.com"))
	organization, err := object.GetOrganization("admin/lab-a")
	if err != nil {
		t.Fatal(err)
	}
	organization.MfaItems = []*object.MfaItem{{Name: object.TotpType, Rule: "Required"}}
	ok, err := object.UpdateOrganization("admin/lab-a", organization, true, "en")
	must(t, ok, err)
	addTestUser(t, &object.User{Owner: "lab-a", Name: "alice", Custom: "ext-1", IsForbidden: true})

	response, username := signinRequest(t, "Login", nil, "", "/api/login", providerSigninBody(application, "signin"))
	if username != "" || !strings.Contains(response, "forbidden") {
		t.Errorf("signed in as %q: %.300s", username, response)
	}
}

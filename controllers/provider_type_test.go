// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controllers

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestProviderSwapAndTypeChangeKeepAccountsApart(t *testing.T) {
	initTestDb(t)
	for _, name := range []string{"oidc-a", "oidc-b"} {
		ok, err := object.AddProvider(&object.Provider{Owner: "admin", Name: name, Category: "OAuth", Type: "OIDC"})
		must(t, ok, err)
	}
	application := addTestApp(t, "lab-a", &object.ProviderItem{Name: "oidc-a"})
	addTestUser(t, &object.User{Owner: "lab-a", Name: "alice", Oidc: "subject-of-a"})
	admin := map[string]string{"username": "built-in/admin"}
	post := func(method string, url string, value interface{}) string {
		body, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		response, _ := signinRequest(t, method, admin, "", url, string(body))
		return response
	}

	application.Providers = []*object.ProviderItem{{Name: "oidc-b"}}
	response := post("UpdateApplication", "/api/update-application?id=admin/app-lab-a", application)
	if !strings.Contains(response, "OIDC") {
		t.Errorf("swapped the provider: %.300s", response)
	}

	provider := &object.Provider{Owner: "admin", Name: "oidc-a", Category: "OAuth", Type: "Custom"}
	response = post("UpdateProvider", "/api/update-provider?id=admin/oidc-a", provider)
	if !strings.Contains(response, "OIDC") {
		t.Errorf("changed the type: %.300s", response)
	}

	application.Providers = []*object.ProviderItem{{Name: "oidc-a"}, {Name: "oidc-b"}}
	response = post("UpdateApplication", "/api/update-application?id=admin/app-lab-a", application)
	if !strings.Contains(response, "OIDC") {
		t.Errorf("added a second provider: %.300s", response)
	}
}

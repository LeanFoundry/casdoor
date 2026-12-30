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
	"time"

	"github.com/LeanFoundry/door/object"
)

func addScopeApp(t *testing.T) (*object.User, *object.Application) {
	addTestApp(t, "lab-a")
	application, err := object.GetApplication("admin/app-lab-a")
	if err != nil {
		t.Fatal(err)
	}
	application.CustomScopes = []*object.ScopeDescription{{Scope: "files:read"}, {Scope: "files:write"}}
	application.GrantTypes = []string{"token"}
	ok, err := object.UpdateApplication("admin/app-lab-a", application, true, "en", nil)
	must(t, ok, err)
	user := addTestUser(t, &object.User{Owner: "lab-a", Name: "alice"})
	user.ApplicationScopes = []object.ConsentRecord{{Application: "admin/app-lab-a", DeniedScopes: []string{"files:read"}}}
	ok, err = object.UpdateUser(user.GetId(), user, []string{"application_scopes"}, false)
	must(t, ok, err)
	return user, application
}

func TestImplicitFlowHonorsConsent(t *testing.T) {
	initTestDb(t)
	user, _ := addScopeApp(t)
	session := map[string]string{"username": user.GetId()}
	body := `{"type": "token", "application": "app-lab-a"}`

	response, _ := signinRequest(t, "Login", session, "", "/api/login?scope=files%3Awrite", body)
	// the sign-in page forwards the code in data for prompt=none
	if !strings.Contains(response, `"data": "consent_required"`) {
		t.Errorf("an undecided scope was granted: %.300s", response)
	}

	response, _ = signinRequest(t, "Login", session, "", "/api/login?scope=profile+files%3Aread", body)
	tokens, err := object.GetTokens("admin", "lab-a")
	if err != nil || len(tokens) != 1 || tokens[0].Scope != "profile" {
		t.Errorf("want one token with the scope profile: %v %.300s", err, response)
	}
}

func TestDeviceFlowHonorsConsent(t *testing.T) {
	initTestDb(t)
	user, application := addScopeApp(t)
	session := map[string]string{"username": user.GetId()}
	approve := func(userCode string, scope string) (string, object.DeviceAuthCache) {
		cache := object.DeviceAuthCache{ApplicationId: application.GetId(), Scope: scope, RequestAt: time.Now()}
		object.DeviceAuthMap.Store("device-"+userCode, cache)
		cache.UserName = "device-" + userCode
		object.DeviceAuthMap.Store(userCode, cache)
		response, _ := signinRequest(t, "Login", session, "", "/api/login", `{"type": "device", "application": "app-lab-a", "userCode": "`+userCode+`"}`)
		stored, _ := object.DeviceAuthMap.Load("device-" + userCode)
		return response, stored.(object.DeviceAuthCache)
	}

	response, cache := approve("undecided", "files:write")
	if !strings.Contains(response, "consent_required") || cache.UserSignIn {
		t.Errorf("an undecided scope was approved: %.300s", response)
	}
	response, cache = approve("denied", "profile files:read")
	if !cache.UserSignIn || cache.Scope != "profile" {
		t.Errorf("want the scope profile, got %q: %.300s", cache.Scope, response)
	}
}

func TestConsentCoversScopePatterns(t *testing.T) {
	initTestDb(t)
	user, application := addScopeApp(t)
	application.Scopes = []*object.ScopeItem{{Name: "profile"}, {Name: "files:read"}, {Name: "files:write"}}
	ok, err := object.UpdateApplication("admin/app-lab-a", application, true, "en", nil)
	must(t, ok, err)
	session := map[string]string{"username": user.GetId()}
	login := func(scope string) string {
		response, _ := signinRequest(t, "Login", session, "", "/api/login?scope="+scope, `{"type": "token", "application": "app-lab-a"}`)
		return response
	}

	response := login("files%3Aw.*")
	if !strings.Contains(response, "consent_required") {
		t.Errorf("an undecided scope was granted: %.300s", response)
	}
	login("profile+files%3Ar.*")
	tokens, err := object.GetTokens("admin", "lab-a")
	if err != nil || len(tokens) != 1 || tokens[0].Scope != "profile" {
		t.Errorf("a denied scope was granted: %v, %v", err, tokens)
	}

	// the consent page asks for each scope a pattern stands for
	body := `{"application": "admin/app-lab-a", "grantedScopes": ["files:write"], "clientId": "` + application.ClientId + `", "responseType": "code", "redirectUri": "https://app.example/callback", "scope": "files:w.*"}`
	response, _ = signinRequest(t, "GrantConsent", session, "", "/api/grant-consent", body)
	record := getTestUser(t, user.GetId()).ApplicationScopes[0]
	if len(record.GrantedScopes) != 1 || record.GrantedScopes[0] != "files:write" {
		t.Errorf("granted %v: %.300s", record.GrantedScopes, response)
	}
}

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
	"fmt"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestProviderSignupGetsARandomUserId(t *testing.T) {
	initTestDb(t)
	application := addTestApp(t, "lab-a", addFakeProvider(t, "ext-1", "ext@example.com"))

	response, username := signinRequest(t, "Login", nil, "", "/api/login", providerSigninBody(application, "signup"))
	if username == "" {
		t.Fatalf("the signup failed: %.500s", response)
	}
	user := getTestUser(t, username)
	if user.Id == "ext-1" || user.Id == "" || user.Custom != "ext-1" {
		t.Errorf("id %q, custom %q", user.Id, user.Custom)
	}

	_, again := signinRequest(t, "Login", nil, "", "/api/login", providerSigninBody(application, "signin"))
	if again != username {
		t.Errorf("the next sign-in got %q", again)
	}
}

func TestSamlNameIdFindsTheUserAgain(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")
	user := addTestUser(t, &object.User{Owner: "lab-a", Name: "alice"})

	// Keycloak has no user column, the NameID is opaque
	provider := &object.Provider{Name: "provider-saml", Category: "SAML", Type: "Keycloak"}
	_, err := linkUserByProvider(user, provider, "opaque-name-id")
	if err != nil {
		t.Fatal(err)
	}
	found, err := getUserByProvider("lab-a", provider, "opaque-name-id")
	if err != nil || found == nil || found.Name != "alice" {
		t.Errorf("got %v, %v", found, err)
	}
}

func TestUnlinkForgetsTheSamlNameId(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")

	for name, providerType := range map[string]string{"alice": "Keycloak", "bob": "Custom"} {
		user := addTestUser(t, &object.User{Owner: "lab-a", Name: name})
		provider := &object.Provider{Name: "provider-saml", Category: "SAML", Type: providerType}
		_, err := linkUserByProvider(user, provider, name+"-name-id")
		if err != nil {
			t.Fatal(err)
		}

		body := fmt.Sprintf(`{"providerType":%q,"providerName":"provider-saml","user":{"owner":"lab-a","name":%q}}`, providerType, name)
		response, _ := signinRequest(t, "Unlink", map[string]string{"username": "built-in/admin"}, "", "/api/unlink", body)

		found, err := getUserByProvider("lab-a", provider, name+"-name-id")
		if err != nil || found != nil || !strings.Contains(response, `"ok"`) {
			t.Errorf("%s: still found %v, %v: %.300s", providerType, found, err, response)
		}
	}
}

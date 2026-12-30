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
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestAdminRevokesConsentOfUser(t *testing.T) {
	initTestDb(t)

	consents := []object.ConsentRecord{{Application: "admin/app-built-in", GrantedScopes: []string{"openid"}}}
	if _, err := object.AddOrganization(&object.Organization{Owner: "admin", Name: "acme"}); err != nil {
		t.Fatal(err)
	}
	if _, err := object.AddApplication(&object.Application{Name: "acme-portal", Organization: "acme"}, "en"); err != nil {
		t.Fatal(err)
	}
	for _, user := range []*object.User{
		{Owner: "acme", Name: "alice", Id: "alice", ApplicationScopes: consents},
		{Owner: "acme", Name: "bob", Id: "bob"},
	} {
		if _, err := object.AddUser(user, "en"); err != nil {
			t.Fatal(err)
		}
	}

	scopesOfAlice := func() int {
		t.Helper()
		alice, err := object.GetUser("acme/alice")
		if err != nil {
			t.Fatal(err)
		}
		return len(alice.ApplicationScopes)
	}

	body := `{"application":"admin/app-built-in","grantedScopes":["openid"]}`
	url := "/api/revoke-consent?id=acme/alice"
	response := callApi(t, "RevokeConsent", "acme/bob", http.MethodPost, url, body).Body.String()
	if scopesOfAlice() != 1 {
		t.Errorf("another user revoked alice's consent: %s", response)
	}

	response = callApi(t, "RevokeConsent", "built-in/admin", http.MethodPost, url, body).Body.String()
	if scopesOfAlice() != 0 {
		t.Errorf("the admin did not revoke alice's consent: %s", response)
	}
}

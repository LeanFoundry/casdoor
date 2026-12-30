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
	"testing"

	"github.com/LeanFoundry/door/form"
	"github.com/LeanFoundry/door/idp"
	"github.com/LeanFoundry/door/object"
)

func TestProviderSignUpWithEmailBoundInvitation(t *testing.T) {
	initUserTest(t)
	_, err := object.AddInvitation(&object.Invitation{Owner: "org1", Name: "inv", Code: "c", DefaultCode: "c", Application: "All", Quota: 5, State: "Active", Email: "bob@partner.com"}, "en")
	if err != nil {
		t.Fatal(err)
	}
	application := &object.Application{Name: "app1", Organization: "org1"}
	organization := &object.Organization{Owner: "admin", Name: "org1", OauthCanonicalEmailDomain: "example.com"}
	// canonicalized: the invited address is the provider's, the user info holds the canonical one
	userInfo := &idp.UserInfo{Username: "bob", Email: "bob@example.com", EmailVerified: true, Extra: map[string]string{"email": "bob@partner.com"}}

	for providerType, want := range map[string]bool{"Google": true, "GitHub": false} {
		invitation, msg := checkProviderInvitationCode(application, organization, &object.Provider{Type: providerType}, userInfo, form.AuthForm{InvitationCode: "c"}, "en")
		if (invitation != nil) != want {
			t.Errorf("%s: invitation = %v (%s)", providerType, invitation, msg)
		}
	}
}

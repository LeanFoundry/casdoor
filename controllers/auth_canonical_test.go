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

	"github.com/LeanFoundry/door/idp"
	"github.com/LeanFoundry/door/object"
)

var (
	googleProvider  = &object.Provider{Type: "Google", EmailRegex: "@contoso\\.com$"}
	azureAdProvider = &object.Provider{Type: "AzureAD"}
)

func TestCanonicalizeAzureAd(t *testing.T) {
	t.Setenv("oauthCanonicalEmailDomain", "lab.example")
	// a workspace domain needs Google's hd claim, which Azure AD never sends
	t.Setenv("oauthWorkspaceDomains", "contoso.com")

	if !isCanonicalEmailProvider(azureAdProvider, nil) || isCanonicalEmailProvider(&object.Provider{Type: "OIDC"}, nil) {
		t.Fatal("Google and AzureAD map to canonical accounts, other types don't")
	}

	info := &idp.UserInfo{Id: "oid-1", Email: "alice@contoso.com", EmailVerified: true}
	if err := canonicalizeUserInfo(azureAdProvider, nil, info); err != nil {
		t.Fatal(err)
	}
	if info.Email != "alice@lab.example" || info.Username != "alice" || info.Extra["email"] != "alice@contoso.com" {
		t.Fatalf("unexpected user info %+v", info)
	}

	info = &idp.UserInfo{Id: "g-1", Email: "alice@contoso.com", EmailVerified: true}
	if err := canonicalizeUserInfo(googleProvider, nil, info); err == nil {
		t.Fatal("a Google account on a workspace domain without hd must be refused")
	}

	// an organization with its own domain ignores the server-wide keys, workspace domains included
	tenant := &object.Organization{OauthCanonicalEmailDomain: "Tenant.Example"}
	info = &idp.UserInfo{Id: "g-2", Email: "bob@contoso.com", EmailVerified: true}
	if err := canonicalizeUserInfo(googleProvider, tenant, info); err != nil || info.Email != "bob@tenant.example" {
		t.Fatalf("unexpected user info %+v, err %v", info, err)
	}

	t.Setenv("oauthCanonicalEmailDomain", "")
	if isCanonicalEmailProvider(azureAdProvider, &object.Organization{}) || !isCanonicalEmailProvider(azureAdProvider, tenant) {
		t.Fatal("without a server-wide domain only an organization with its own domain maps")
	}
}

func TestCanonicalGoogleNeedsEmailRegex(t *testing.T) {
	tenant := &object.Organization{OauthCanonicalEmailDomain: "tenant.example"}
	info := &idp.UserInfo{Id: "g-3", Email: "ceo@example.net", EmailVerified: true}
	if err := canonicalizeUserInfo(&object.Provider{Type: "Google"}, tenant, info); err == nil {
		t.Fatalf("any Google domain became %s", info.Email)
	}
}

func TestCanonicalBindingFirstAccountWins(t *testing.T) {
	cases := []struct {
		user     object.User
		provider *object.Provider
		id       string
		ok       bool
	}{
		{object.User{}, azureAdProvider, "oid-1", true},
		{object.User{AzureAD: "oid-1"}, azureAdProvider, "oid-1", true},
		{object.User{AzureAD: "oid-1"}, azureAdProvider, "oid-2", false},
		{object.User{AzureAD: "oid-1"}, googleProvider, "g-1", false},
		{object.User{Google: "g-1"}, azureAdProvider, "oid-1", false},
		{object.User{Google: "g-1"}, googleProvider, "g-2", false},
		{object.User{Google: "g-1"}, googleProvider, "g-1", true},
	}
	for _, c := range cases {
		user := c.user
		err := checkCanonicalBinding(&user, c.provider, &idp.UserInfo{Id: c.id})
		if (err == nil) != c.ok {
			t.Errorf("user google=%q azuread=%q, %s %s: got %v", c.user.Google, c.user.AzureAD, c.provider.Type, c.id, err)
		}
		if err == nil && !user.EmailVerified {
			t.Errorf("a bound user's canonical email must be marked verified")
		}
	}
}

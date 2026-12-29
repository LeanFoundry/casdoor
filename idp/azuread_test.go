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

package idp

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeAzureAd serves the token endpoint of tenant contoso.com and Graph /me,
// answering /me with graphUser.
func fakeAzureAd(t *testing.T, graphUser string) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/contoso.com/oauth2/v2.0/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("code") != "good-code" || r.Form.Get("code_verifier") != "verifier" ||
			r.Form.Get("client_id") != "cid" || r.Form.Get("client_secret") != "secret" {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"at","token_type":"Bearer","expires_in":3600}`)
	})
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer at" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		fmt.Fprint(w, graphUser)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	oldLogin, oldGraph := azureAdLoginUrl, azureAdGraphUrl
	azureAdLoginUrl, azureAdGraphUrl = server.URL, server.URL+"/me"
	t.Cleanup(func() { azureAdLoginUrl, azureAdGraphUrl = oldLogin, oldGraph })
}

func azureAdLogin(tenant string, code string) (*UserInfo, error) {
	provider, err := GetIdProvider(&ProviderInfo{Type: "AzureAD", ClientId: "cid", ClientSecret: "secret", HostUrl: tenant, CodeVerifier: "verifier"}, "https://auth.example/callback")
	if err != nil {
		return nil, err
	}
	token, err := provider.GetToken(code)
	if err != nil {
		return nil, err
	}
	return provider.GetUserInfo(token)
}

func TestAzureAdMember(t *testing.T) {
	fakeAzureAd(t, `{"id":"oid-1","userPrincipalName":"Alice@Contoso.com","displayName":"Alice","mail":"alice.w@contoso.com","userType":"Member"}`)
	info, err := azureAdLogin("contoso.com", "good-code")
	if err != nil {
		t.Fatal(err)
	}
	if info.Id != "oid-1" || info.Email != "alice@contoso.com" || !info.EmailVerified || info.DisplayName != "Alice" || info.Extra["mail"] != "alice.w@contoso.com" {
		t.Fatalf("unexpected user info %+v", info)
	}
}

func TestAzureAdRefusesGuests(t *testing.T) {
	for _, user := range []string{
		`{"id":"oid-2","userPrincipalName":"bob_gmail.com#EXT#@contoso.onmicrosoft.com","userType":"Guest"}`,
		`{"id":"oid-3","userPrincipalName":"bob_gmail.com#EXT#@contoso.onmicrosoft.com","userType":"Member"}`,
	} {
		fakeAzureAd(t, user)
		if _, err := azureAdLogin("contoso.com", "good-code"); err == nil || !strings.Contains(err.Error(), "guest") {
			t.Fatalf("%s: want a guest refusal, got %v", user, err)
		}
	}
}

func TestAzureAdRefusesBadCodeAndTenants(t *testing.T) {
	fakeAzureAd(t, `{"id":"oid-1","userPrincipalName":"alice@contoso.com"}`)
	if _, err := azureAdLogin("contoso.com", "forged"); err == nil {
		t.Fatal("a code the token endpoint refuses must fail")
	}
	for _, tenant := range []string{"", "common", "Organizations", "consumers", "contoso.com/../common", "a b"} {
		if _, err := azureAdLogin(tenant, "good-code"); err == nil {
			t.Fatalf("tenant %q must be refused", tenant)
		}
	}
	for _, tenant := range []string{"contoso.com", "72f988bf-86f1-41af-91ab-2d7cd011db47", "contoso.onmicrosoft.com"} {
		if err := CheckAzureAdTenant(tenant); err != nil {
			t.Fatalf("tenant %q: %v", tenant, err)
		}
	}
}

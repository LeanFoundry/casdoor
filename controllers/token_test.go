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
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/LeanFoundry/door/object"
	"github.com/beego/beego/v2/server/web"
)

const (
	testRedirectUri = "http://localhost:9000/callback"
	testVerifier    = "0123456789012345678901234567890123456789012"
)

// addTestApplication adds an application of the built-in organization, clientId = name and secret "secret"
func addTestApplication(t *testing.T, name string, change func(application *object.Application)) *object.Application {
	t.Helper()

	application := &object.Application{
		Name:                 name,
		ClientId:             name,
		ClientSecret:         "secret",
		RedirectUris:         []string{testRedirectUri, testRedirectUri + "2"},
		GrantTypes:           []string{"authorization_code", "refresh_token", "client_credentials"},
		ExpireInHours:        1,
		RefreshExpireInHours: 2,
		EnablePassword:       true,
	}
	if _, err := object.AddApplication(application, "en"); err != nil {
		t.Fatal(err)
	}
	if change != nil {
		change(application)
		updateTestApplication(t, application)
	}
	return application
}

func updateTestApplication(t *testing.T, application *object.Application) {
	t.Helper()

	if _, err := object.UpdateApplication(application.GetId(), application, true, "en", nil); err != nil {
		t.Fatal(err)
	}
}

func getTestCode(t *testing.T, application *object.Application, withPkce bool) string {
	t.Helper()

	challenge := ""
	if withPkce {
		sum := sha256.Sum256([]byte(testVerifier))
		challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	}
	code, err := object.GetOAuthCode("built-in/admin", application.ClientId, "", "password", "code", testRedirectUri, "openid", "state", "", challenge, "", "", time.Now().Unix(), "door.example.com", "en")
	if err != nil {
		t.Fatal(err)
	}
	if code.Code == "" {
		t.Fatal(code.Message)
	}
	return code.Code
}

type tokenReply struct {
	Status       int    `json:"-"`
	Active       bool   `json:"active"`
	Error        string `json:"error"`
	Description  string `json:"error_description"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// callToken calls a token endpoint, basic holds the client ID and secret of a Basic header
func callToken(t *testing.T, method string, values url.Values, basic ...string) tokenReply {
	t.Helper()

	handler := web.NewControllerRegister()
	handler.Add("/*", &ApiController{}, web.WithRouterMethods(&ApiController{}, "*:"+method))
	request := httptest.NewRequest(http.MethodPost, "/api/token?"+values.Encode(), nil)
	request.Host = "door.example.com"
	if len(basic) == 2 {
		request.SetBasicAuth(basic[0], basic[1])
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	reply := tokenReply{Status: recorder.Code}
	if recorder.Body.Len() > 0 {
		if err := json.Unmarshal(recorder.Body.Bytes(), &reply); err != nil {
			t.Fatalf("%v: %s", err, recorder.Body.String())
		}
	}
	return reply
}

func exchangeTestCode(t *testing.T, application *object.Application, code string, more url.Values) tokenReply {
	t.Helper()

	values := url.Values{"grant_type": {"authorization_code"}, "client_id": {application.ClientId}, "code": {code}}
	for key, value := range more {
		values[key] = value
	}
	return callToken(t, "GetOAuthToken", values)
}

func refreshTestToken(t *testing.T, application *object.Application, refreshToken string, clientSecret string) tokenReply {
	t.Helper()

	return callToken(t, "RefreshToken", url.Values{"grant_type": {"refresh_token"}, "client_id": {application.ClientId}, "client_secret": {clientSecret}, "refresh_token": {refreshToken}})
}

func TestEmptyClientSecret(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-public", func(application *object.Application) { application.ClientSecret = "" })

	reply := callToken(t, "GetOAuthToken", url.Values{"grant_type": {"client_credentials"}, "client_id": {application.ClientId}})
	if reply.Status != 401 || reply.AccessToken != "" {
		t.Errorf("client_credentials: %+v", reply)
	}
	reply = callToken(t, "IntrospectToken", url.Values{"token": {"x"}}, application.ClientId, "")
	if reply.Status != 401 {
		t.Errorf("introspection: %+v", reply)
	}
	reply = exchangeTestCode(t, application, getTestCode(t, application, false), nil)
	if reply.Status != 401 || reply.AccessToken != "" {
		t.Errorf("code exchange without PKCE: %+v", reply)
	}
	reply = exchangeTestCode(t, application, getTestCode(t, application, true), url.Values{"code_verifier": {testVerifier}})
	if reply.AccessToken == "" {
		t.Errorf("code exchange of a public client with PKCE: %+v", reply)
	}
	reply = refreshTestToken(t, application, reply.RefreshToken, "")
	if reply.AccessToken == "" {
		t.Errorf("refresh of a public client: %+v", reply)
	}
}

func TestConfidentialClientWithPkceNeedsSecret(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-pkce", nil)

	tokens := exchangeTestCode(t, application, getTestCode(t, application, true), url.Values{"code_verifier": {testVerifier}, "client_secret": {"secret"}})
	if tokens.RefreshToken == "" {
		t.Fatalf("code exchange: %+v", tokens)
	}
	reply := callToken(t, "RevokeToken", url.Values{"client_id": {application.ClientId}, "token": {tokens.RefreshToken}})
	if reply.Error != object.InvalidClient {
		t.Errorf("revoke without the secret: %+v", reply)
	}
	reply = refreshTestToken(t, application, tokens.RefreshToken, "")
	if reply.Error != object.InvalidClient {
		t.Errorf("refresh without the secret: %+v", reply)
	}
}

func TestRefreshWithCustomTokenAttributes(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-custom", func(application *object.Application) {
		application.TokenFormat = "JWT-Custom"
		application.TokenAttributes = []*object.JwtItem{
			{Name: "roles", Category: "Static Value", Value: "admin", Type: "Array"},
			{Name: "email", Category: "Static Value", Value: "a@example.com", Type: "Array"},
			{Name: "name", Category: "Static Value", Value: "someone", Type: "Array"},
		}
	})

	tokens := exchangeTestCode(t, application, getTestCode(t, application, false), url.Values{"client_secret": {"secret"}})
	if tokens.RefreshToken == "" {
		t.Fatalf("code exchange: %+v", tokens)
	}
	reply := callToken(t, "IntrospectToken", url.Values{"token": {tokens.AccessToken}}, application.ClientId, "secret")
	if !reply.Active {
		t.Errorf("introspection: %+v", reply)
	}
	reply = refreshTestToken(t, application, tokens.RefreshToken, "secret")
	if reply.AccessToken == "" {
		t.Errorf("refresh: %+v", reply)
	}
}

func TestParallelRefresh(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-parallel", nil)

	tokens := exchangeTestCode(t, application, getTestCode(t, application, false), url.Values{"client_secret": {"secret"}})
	if tokens.RefreshToken == "" {
		t.Fatalf("code exchange: %+v", tokens)
	}

	replies := make([]tokenReply, 6)
	var wg sync.WaitGroup
	for i := range replies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			replies[i] = refreshTestToken(t, application, tokens.RefreshToken, "secret")
		}()
	}
	wg.Wait()

	succeeded := 0
	for _, reply := range replies {
		if reply.RefreshToken != "" {
			succeeded++
		} else if reply.Error != object.InvalidGrant {
			t.Errorf("unexpected reply: %+v", reply)
		}
	}
	if succeeded != 1 {
		t.Errorf("%d refreshes of one refresh token succeeded", succeeded)
	}
}

func TestRefreshTokenGrantType(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-grant", nil)

	tokens := exchangeTestCode(t, application, getTestCode(t, application, false), url.Values{"client_secret": {"secret"}})
	if tokens.RefreshToken == "" {
		t.Fatalf("code exchange: %+v", tokens)
	}

	application.GrantTypes = []string{"authorization_code"}
	updateTestApplication(t, application)

	reply := refreshTestToken(t, application, tokens.RefreshToken, "secret")
	if reply.Error != object.UnsupportedGrantType {
		t.Errorf("refresh with the grant off: %+v", reply)
	}
	reply = exchangeTestCode(t, application, getTestCode(t, application, false), url.Values{"client_secret": {"secret"}})
	if reply.AccessToken == "" || reply.RefreshToken != "" {
		t.Errorf("code exchange with the grant off: %+v", reply)
	}
}

func TestCodeExchangeRedirectUri(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-redirect", nil)

	for _, tc := range []struct {
		redirectUri string
		accepted    bool
	}{
		{"", true},
		{testRedirectUri, true},
		{testRedirectUri + "2", false},
	} {
		values := url.Values{"client_secret": {"secret"}}
		if tc.redirectUri != "" {
			values.Set("redirect_uri", tc.redirectUri)
		}
		reply := exchangeTestCode(t, application, getTestCode(t, application, false), values)
		if (reply.AccessToken != "") != tc.accepted {
			t.Errorf("redirect_uri %q: %+v", tc.redirectUri, reply)
		}
	}
}

func TestDeviceCodeExchange(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-device", func(application *object.Application) {
		application.GrantTypes = []string{"urn:ietf:params:oauth:grant-type:device_code"}
	})

	exchange := func(clientSecret string) tokenReply {
		object.DeviceAuthMap.Store("device-code", object.DeviceAuthCache{UserSignIn: true, UserName: "built-in/admin", ClientId: application.ClientId, RequestAt: time.Now()})
		return callToken(t, "GetOAuthToken", url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}, "client_id": {application.ClientId}, "client_secret": {clientSecret}, "device_code": {"device-code"}})
	}

	if reply := exchange("wrong"); reply.Error != object.InvalidClient {
		t.Errorf("wrong secret: %+v", reply)
	}
	if reply := exchange(""); reply.AccessToken == "" {
		t.Errorf("no secret: %+v", reply)
	}

	user, err := object.GetUser("built-in/admin")
	if err != nil {
		t.Fatal(err)
	}
	user.IsDeleted = true
	if _, err = object.UpdateUser(user.GetId(), user, []string{"is_deleted"}, true); err != nil {
		t.Fatal(err)
	}
	if reply := exchange("secret"); reply.Error != object.InvalidGrant {
		t.Errorf("deleted user: %+v", reply)
	}
}

func TestBadClientAssertionIsOAuthError(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-assertion", nil)

	values := url.Values{"grant_type": {"client_credentials"}, "client_id": {application.ClientId}, "client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"}, "client_assertion": {"not-a-jwt"}}
	if reply := callToken(t, "GetOAuthToken", values); reply.Status != 401 || reply.Error != object.InvalidClient {
		t.Errorf("%+v", reply)
	}
}

func TestBasicAuthWithClientIdInRequest(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-basic", nil)

	values := url.Values{"grant_type": {"client_credentials"}, "client_id": {application.ClientId}}
	if reply := callToken(t, "GetOAuthToken", values, application.ClientId, "secret"); reply.AccessToken == "" {
		t.Errorf("token: %+v", reply)
	}
	if reply := callToken(t, "IntrospectToken", url.Values{"client_id": {application.ClientId}, "token": {"x"}}, application.ClientId, "secret"); reply.Status != 200 {
		t.Errorf("introspect: %+v", reply)
	}
	// the body has to be the error alone, not followed by the introspection result
	if reply := callToken(t, "IntrospectToken", url.Values{"token": {"x"}}, application.ClientId, "wrong"); reply.Status != 401 {
		t.Errorf("introspect with a wrong secret in the header: %+v", reply)
	}
	if reply := callToken(t, "RevokeToken", url.Values{"client_id": {application.ClientId}, "token": {"x"}}, application.ClientId, "wrong"); reply.Error != object.InvalidClient {
		t.Errorf("revoke with a wrong secret in the header: %+v", reply)
	}
	addTestApplication(t, "another-client", nil)
	if reply := callToken(t, "GetOAuthToken", values, "another-client", "secret"); reply.Error != object.InvalidClient {
		t.Errorf("two client IDs: %+v", reply)
	}
}

func TestBasicHeaderOfProxyIsIgnored(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-proxy", nil)

	more := url.Values{"code_verifier": {testVerifier}}
	values := url.Values{"grant_type": {"authorization_code"}, "client_id": {application.ClientId}, "code": {getTestCode(t, application, true)}, "code_verifier": more["code_verifier"]}
	if reply := callToken(t, "GetOAuthToken", values, "proxy-user", "proxy-password"); reply.AccessToken == "" {
		t.Errorf("public client behind a proxy with Basic authentication: %+v", reply)
	}
}

func TestImplicitLoginWithoutRefreshGrant(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-implicit", func(application *object.Application) {
		application.GrantTypes = []string{"authorization_code", "token"}
	})

	target := "/api/login?clientId=" + application.ClientId + "&responseType=token&redirectUri=" + url.QueryEscape(testRedirectUri) + "&scope=profile"
	body := callApi(t, "Login", "built-in/admin", http.MethodPost, target, `{"type": "token", "application": "app-implicit", "organization": "built-in"}`).Body.String()

	response := struct{ Data, Data2 string }{}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	if response.Data == "" || response.Data2 != "" {
		t.Errorf("access token %v, refresh token %v: %.200s", response.Data != "", response.Data2 != "", body)
	}
}

func TestRevokeInternalError(t *testing.T) {
	initTestDb(t)
	application := addTestApplication(t, "app-revoke", nil)

	session := object.GetSession("", -1, -1, "", "", "", "")
	defer session.Close()
	if err := session.Engine().DropTables(&object.Token{}); err != nil {
		t.Fatal(err)
	}

	reply := callToken(t, "RevokeToken", url.Values{"client_id": {application.ClientId}, "client_secret": {"secret"}, "token": {"x"}})
	if reply.Status != 500 || reply.Error != "server_error" {
		t.Errorf("%+v", reply)
	}
}

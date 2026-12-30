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
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/proxy"
	"github.com/beego/beego/v2/server/web"
	beegocontext "github.com/beego/beego/v2/server/web/context"
)

// signinRequest runs one ApiController method with a prepared session, it returns the response body
// and the user the session is signed in as afterwards
func signinRequest(t *testing.T, method string, session map[string]string, origin string, url string, body string) (string, string) {
	t.Helper()

	handler := web.NewControllerRegister()
	handler.Add("/*", &ApiController{}, web.WithRouterMethods(&ApiController{}, "*:"+method))
	err := handler.InsertFilter("/*", web.BeforeExec, func(ctx *beegocontext.Context) {
		for key, value := range session {
			_ = ctx.Input.CruSession.Set(ctx.Request.Context(), key, value)
		}
	})
	if err != nil {
		t.Fatal(err)
	}

	username := ""
	err = handler.InsertFilter("/*", web.AfterExec, func(ctx *beegocontext.Context) {
		username, _ = ctx.Input.CruSession.Get(context.Background(), "username").(string)
	}, web.WithReturnOnOutput(false))
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, url, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder.Body.String(), username
}

func must(t *testing.T, _ bool, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// addTestApp creates the organization with one application that takes password sign-ins and the given providers
func addTestApp(t *testing.T, organization string, items ...*object.ProviderItem) *object.Application {
	t.Helper()

	ok, err := object.AddOrganization(&object.Organization{Owner: "admin", Name: organization, PasswordType: "plain"})
	must(t, ok, err)
	application := &object.Application{
		Name:           "app-" + organization,
		Organization:   organization,
		EnablePassword: true,
		EnableSignUp:   true,
		Providers:      items,
		SignupItems:    []*object.SignupItem{{Name: "Username", Visible: true}},
	}
	ok, err = object.AddApplication(application, "en")
	must(t, ok, err)
	return application
}

func addTestUser(t *testing.T, user *object.User) *object.User {
	t.Helper()

	user.Password = "secret"
	user.Type = "normal-user"
	ok, err := object.AddUser(user, "en")
	must(t, ok, err)
	return getTestUser(t, user.GetId())
}

func getTestUser(t *testing.T, id string) *object.User {
	t.Helper()

	user, err := object.GetUser(id)
	if err != nil {
		t.Fatal(err)
	}
	return user
}

// addFakeProvider creates a Custom OAuth provider served by a local server that signs in the given account
func addFakeProvider(t *testing.T, id string, email string) *object.ProviderItem {
	t.Helper()

	server := newFakeIdp(t, id, email)
	proxy.InitHttpClient()
	ok, err := object.AddProvider(&object.Provider{
		Owner: "admin", Name: "provider-fake", Category: "OAuth", Type: "Custom",
		ClientId: "client", ClientSecret: "secret",
		CustomAuthUrl: server.URL + "/auth", CustomTokenUrl: server.URL + "/token", CustomUserInfoUrl: server.URL + "/userinfo",
		UserMapping: map[string]string{"id": "id", "username": "username", "displayName": "username", "email": "email"},
	})
	must(t, ok, err)
	return &object.ProviderItem{Name: "provider-fake", CanSignUp: true, CanSignIn: true, BindingRule: &[]string{}}
}

func newFakeIdp(t *testing.T, id string, email string) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/token") {
			fmt.Fprint(w, `{"access_token": "token", "token_type": "Bearer", "expires_in": 3600}`)
			return
		}
		fmt.Fprintf(w, `{"id": %q, "username": "ext", "email": %q, "verified_email": true}`, id, email)
	}))
	t.Cleanup(server.Close)
	return server
}

func providerSigninBody(application *object.Application, method string) string {
	return fmt.Sprintf(`{"type": "login", "application": %q, "provider": "provider-fake", "method": %q, "code": "code", "state": %q}`, application.Name, method, application.Name)
}

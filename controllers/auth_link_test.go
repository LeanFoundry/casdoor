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
	"net/url"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/proxy"
)

type rewriteTransport struct{ target *url.URL }

func (rt rewriteTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r.URL.Scheme, r.URL.Host = rt.target.Scheme, rt.target.Host
	return http.DefaultTransport.RoundTrip(r)
}

func addSharedGoogleApp(t *testing.T) *object.Application {
	server := newFakeIdp(t, "google-1", "someone@gmail.com")
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy.InitHttpClient()
	proxy.ProxyHttpClient = &http.Client{Transport: rewriteTransport{target}}

	ok, err := object.AddProvider(&object.Provider{Owner: "admin", Name: "provider-fake", Category: "OAuth", Type: "Google", ClientId: "client", ClientSecret: "secret", EmailRegex: ".*"})
	must(t, ok, err)
	application := &object.Application{Name: "app-shared", Organization: "built-in", IsShared: true, Providers: []*object.ProviderItem{{Name: "provider-fake", CanSignIn: true}}}
	ok, err = object.AddApplication(application, "en")
	must(t, ok, err)
	return application
}

func TestLinkUsesTheUsersOrganization(t *testing.T) {
	initTestDb(t)
	shared := addSharedGoogleApp(t)
	addTestApp(t, "lab-b")
	organization, err := object.GetOrganization("admin/lab-b")
	if err != nil {
		t.Fatal(err)
	}
	organization.OauthCanonicalEmailDomain = "b.example"
	ok, err := object.UpdateOrganization("admin/lab-b", organization, true, "en")
	must(t, ok, err)
	user := addTestUser(t, &object.User{Owner: "lab-b", Name: "bob", Email: "bob@b.example"})

	response, _ := signinRequest(t, "Login", map[string]string{"username": user.GetId()}, "", "/api/login", providerSigninBody(shared, "link"))
	if getTestUser(t, user.GetId()).Google != "" || !strings.Contains(response, "signs in as someone@b.example") {
		t.Errorf("the canonical rule of the user's organization was skipped: %.300s", response)
	}
}

func TestLinkRefusesForeignApplicationAndUnknownUser(t *testing.T) {
	initTestDb(t)
	application := addTestApp(t, "lab-a", addFakeProvider(t, "ext-1", "ext@example.com"))
	addTestApp(t, "lab-b")
	user := addTestUser(t, &object.User{Owner: "lab-b", Name: "bob"})

	response, _ := signinRequest(t, "Login", map[string]string{"username": user.GetId()}, "", "/api/login", providerSigninBody(application, "link"))
	if getTestUser(t, user.GetId()).Custom != "" || !strings.Contains(response, "Unauthorized operation") {
		t.Errorf("linked through another organization's application: %.300s", response)
	}

	response, _ = signinRequest(t, "Login", map[string]string{"username": "lab-a/ghost"}, "", "/api/login", providerSigninBody(application, "link"))
	if !strings.Contains(response, "doesn't exist") {
		t.Errorf("a session of a deleted user was not answered: %.300s", response)
	}
}

func TestProviderOfAnotherApplicationIsRefused(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a", addFakeProvider(t, "ext-1", "ext@example.com"))
	other := addTestApp(t, "lab-b")

	response, _ := signinRequest(t, "Login", nil, "", "/api/login", providerSigninBody(other, "signin"))
	if !strings.Contains(response, "is not enabled for the application") {
		t.Errorf("unexpected answer: %.300s", response)
	}
}

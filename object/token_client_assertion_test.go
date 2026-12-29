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

package object

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestClientAssertionIssuedByClientId(t *testing.T) {
	initTestDb(t)

	cert := addTestCert(t, "built-in", "cert-client")
	application := &Application{Name: "app-jwt", ClientId: "jwt-client", ClientCert: "cert-client"}
	if _, err := AddApplication(application, "en"); err != nil {
		t.Fatal(err)
	}

	claims := jwt.RegisteredClaims{
		Issuer:    "jwt-client",
		Subject:   "jwt-client",
		Audience:  []string{"https://door.example.com/api/login/oauth/access_token"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}
	key, err := getJwtSigningKey(jwt.SigningMethodRS256, cert)
	if err != nil {
		t.Fatal(err)
	}
	assertion, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}

	ok, _, err := ValidateClientAssertion(assertion, "jwt-client", "door.example.com")
	if err != nil || !ok {
		t.Errorf("ok = %v, err = %v", ok, err)
	}
}

func signTestAssertion(t *testing.T, cert *Cert, issuer string) string {
	t.Helper()

	claims := jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   issuer,
		Audience:  []string{"https://door.example.com/api/login/oauth/access_token"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}
	key, err := getJwtSigningKey(jwt.SigningMethodRS256, cert)
	if err != nil {
		t.Fatal(err)
	}
	res, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestClientAssertionOfSharedApplication(t *testing.T) {
	initTestDb(t)

	cert := addTestCert(t, "admin", "cert-client")
	application := &Application{Name: "app-shared", ClientId: "shared-client", IsShared: true, ClientCert: "cert-client"}
	if _, err := AddApplication(application, "en"); err != nil {
		t.Fatal(err)
	}

	ok, _, err := ValidateClientAssertion(signTestAssertion(t, cert, "shared-client-org-acme"), "shared-client-org-acme", "door.example.com")
	if err != nil || !ok {
		t.Errorf("client ID with the organization: ok = %v, err = %v", ok, err)
	}

	// an organization's cert of the same name must not stand in for the one of a shared application
	evil := addTestCert(t, "acme", "cert-client")
	ok, _, _ = ValidateClientAssertion(signTestAssertion(t, evil, "shared-client-org-acme"), "shared-client-org-acme", "door.example.com")
	if ok {
		t.Error("an assertion signed with an organization's own cert is accepted")
	}

	renamed := *cert
	renamed.Name = "cert-client-2"
	if _, err = UpdateCert(cert.GetId(), &renamed); err != nil {
		t.Fatal(err)
	}
	application, err = GetApplication("admin/app-shared")
	if err != nil {
		t.Fatal(err)
	}
	if application.ClientCert != "cert-client-2" {
		t.Errorf("client cert after the rename = %s", application.ClientCert)
	}
}

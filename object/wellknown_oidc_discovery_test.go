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
	"slices"
	"testing"
)

func addTestCert(t *testing.T, owner string, name string) *Cert {
	t.Helper()

	cert := &Cert{Owner: owner, Name: name, Type: "x509", Scope: "JWT", CryptoAlgorithm: "RS256", BitSize: 2048, ExpireInYears: 1}
	if _, err := AddCert(cert); err != nil {
		t.Fatal(err)
	}
	return cert
}

func getTestKeyIds(t *testing.T, applicationName string, organizationName string) []string {
	t.Helper()

	jwks, err := GetJsonWebKeySet(applicationName)
	if organizationName != "" {
		jwks, err = GetJsonWebKeySetByOrganization(organizationName)
	}
	if err != nil {
		t.Fatal(err)
	}

	keyIds := []string{}
	for _, key := range jwks.Keys {
		keyIds = append(keyIds, key.KeyID)
	}
	slices.Sort(keyIds)
	return keyIds
}

func TestJsonWebKeySetOfOrganizationCerts(t *testing.T) {
	initTestDb(t)

	if _, err := AddOrganization(&Organization{Owner: "admin", Name: "acme", UseOrganizationIssuer: true}); err != nil {
		t.Fatal(err)
	}
	addTestCert(t, "acme", "cert-acme")
	addTestCert(t, "other", "cert-other")
	addTestCert(t, "admin", "cert-unused")
	if _, err := AddApplication(&Application{Name: "app-acme", Organization: "acme", Cert: "cert-acme"}, "en"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddApplication(&Application{Name: "app-shared", Organization: "acme", Cert: "cert-built-in"}, "en"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		application string
		want        []string
	}{
		{"", []string{"cert-built-in", "cert-unused"}},
		{"no-such-app", []string{"cert-built-in", "cert-unused"}},
		{"app-acme", []string{"cert-acme"}},
	} {
		if got := getTestKeyIds(t, tc.application, ""); !slices.Equal(got, tc.want) {
			t.Errorf("key set of application %q = %v, want %v", tc.application, got, tc.want)
		}
	}

	// every global cert: a shared application of another organization signs for this issuer too
	if got, want := getTestKeyIds(t, "", "acme"), []string{"cert-acme", "cert-built-in", "cert-unused"}; !slices.Equal(got, want) {
		t.Errorf("key set of the organization = %v, want %v", got, want)
	}

	discovery, err := GetOidcDiscoveryByOrganization("door.example.com", "acme")
	if err != nil {
		t.Fatal(err)
	}
	if want := "https://door.example.com/orgs/acme/.well-known/jwks"; discovery.JwksUri != want {
		t.Errorf("jwks_uri = %s, want %s", discovery.JwksUri, want)
	}
}

func TestJsonWebKeySetOmitsRsaAlgorithm(t *testing.T) {
	initTestDb(t)

	jwks, err := GetJsonWebKeySet("")
	if err != nil {
		t.Fatal(err)
	}
	if len(jwks.Keys) == 0 {
		t.Fatal("no keys")
	}
	for _, key := range jwks.Keys {
		if key.Algorithm != "" {
			t.Errorf("the RSA key %s names the algorithm %s, a token may use another RSA algorithm", key.KeyID, key.Algorithm)
		}
	}
}

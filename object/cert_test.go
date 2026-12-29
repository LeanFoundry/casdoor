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

import "testing"

func TestCheckCertNameKeyIds(t *testing.T) {
	initTestDb(t)

	cert := addTestCert(t, "acme", "cert-acme")

	for _, tc := range []struct {
		name    string
		change  func(cert *Cert)
		refused bool
	}{
		{"key ID of another owner's cert", func(cert *Cert) { cert.KeyId = "cert-built-in" }, true},
		{"previous key ID of another owner's cert", func(cert *Cert) { cert.PreviousKeyId = "cert-built-in" }, true},
		{"own key ID", func(cert *Cert) { cert.KeyId = "acme-key" }, false},
	} {
		changed := *cert
		tc.change(&changed)
		err := CheckCertName(&changed, cert.GetId(), "en")
		if (err != nil) != tc.refused {
			t.Errorf("%s: err = %v, want refused = %v", tc.name, err, tc.refused)
		}
	}

	cert.KeyId = "acme-key"
	if _, err := UpdateCert(cert.GetId(), cert); err != nil {
		t.Fatal(err)
	}
	err := CheckCertName(&Cert{Owner: "other", Name: "acme-key"}, "", "en")
	if err == nil {
		t.Error("a cert named like the key ID of another owner's cert is accepted")
	}
}

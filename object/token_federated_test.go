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
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/LeanFoundry/door/proxy"
)

func TestFederatedKeyOfSilentIssuer(t *testing.T) {
	proxy.InitHttpClient()
	timeout := federatedHttpTimeout
	federatedHttpTimeout = time.Second
	defer func() { federatedHttpTimeout = timeout }()

	release := make(chan struct{})
	asked := make(chan struct{}, 1)
	silent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked <- struct{}{}
		<-release
	}))
	defer silent.Close()
	defer close(release)
	other := httptest.NewServer(http.NotFoundHandler())
	defer other.Close()

	get := func(server *httptest.Server) chan error {
		done := make(chan error, 1)
		go func() {
			_, err := getFederatedKey(&FederatedCredential{Issuer: server.URL, JwksUri: server.URL}, "key", false)
			done <- err
		}()
		return done
	}

	silentDone := get(silent)
	<-asked
	select {
	case <-get(other):
	case <-time.After(500 * time.Millisecond):
		t.Error("a silent issuer blocks the keys of another issuer")
	}

	select {
	case err := <-silentDone:
		if err == nil {
			t.Error("no error for a silent issuer")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the request to a silent issuer has no timeout")
	}

	// the failure is remembered, the issuer is not asked again at once
	select {
	case <-get(silent):
	case <-time.After(500 * time.Millisecond):
		t.Error("the silent issuer is asked again")
	}
}

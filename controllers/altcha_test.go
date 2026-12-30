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
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestAltchaServerAnswerIsNotShown(t *testing.T) {
	initTestDb(t)
	reached := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached++
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = fmt.Fprint(w, r.URL.Query().Get("answer")+"internal-secret")
	}))
	defer server.Close()

	for _, owner := range []string{"admin", "acme"} {
		_, err := object.AddProvider(&object.Provider{Owner: owner, Name: "altcha-" + owner, Category: "Captcha", Type: "ALTCHA", Endpoint: server.URL})
		if err != nil {
			t.Fatal(err)
		}

		reached = 0
		query := url.Values{"applicationId": {owner + "/altcha-" + owner}, "captchaType": {"ALTCHA"}, "captchaToken": {"t"}, "clientSecret": {"s"}}
		response := callApi(t, "VerifyCaptcha", "", http.MethodPost, "/api/verify-captcha?"+query.Encode(), "").Body.String()
		if !strings.Contains(response, `"status": "error"`) || strings.Contains(response, "internal-secret") {
			t.Errorf("%s: %s", owner, response)
		}
		// only the providers of the global admins may reach the intranet
		if (reached > 0) != (owner == "admin") {
			t.Errorf("%s: the server was called %d times", owner, reached)
		}
	}
}

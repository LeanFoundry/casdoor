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
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/util"
)

func TestRememberedDevicesAreForgotten(t *testing.T) {
	initTestDb(t)
	remember := func() {
		user, err := object.GetUser("built-in/admin")
		if err != nil {
			t.Fatal(err)
		}
		user.MfaRememberDeadline = "2999-01-01T00:00:00Z"
		if _, err = object.UpdateUser(user.GetId(), user, []string{"mfa_remember_deadline"}, true); err != nil {
			t.Fatal(err)
		}
	}
	check := func(method string, target string, body string) {
		t.Helper()
		remember()
		response := callApi(t, method, "built-in/admin", http.MethodPost, target, body).Body.String()
		user, err := object.GetUser("built-in/admin")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(response, `"status": "ok"`) || user.MfaRememberDeadline != "" {
			t.Errorf("%s: deadline %q, %.200s", method, user.MfaRememberDeadline, response)
		}
	}

	check("DeleteMfa", "/api/delete-mfa?owner=built-in&name=admin", "")
	check("SetPassword", "/api/set-password?userOwner=built-in&userName=admin&newPassword=newpassword1", "")
	check("UpdateUser", "/api/update-user?id=built-in/admin&columns=password", `{"owner": "built-in", "name": "admin", "password": "newpassword2"}`)
}

func TestSaveKeepsRememberedDevicesForgotten(t *testing.T) {
	initTestDb(t)
	callApi(t, "DeleteMfa", "built-in/admin", http.MethodPost, "/api/delete-mfa?owner=built-in&name=admin", "")

	admin, err := object.GetUser("built-in/admin")
	if err != nil {
		t.Fatal(err)
	}
	// the page was loaded before the MFA was deleted
	body := `{"owner": "built-in", "name": "admin", "id": "` + admin.Id + `", "displayName": "Admin", "mfaRememberDeadline": "2999-01-01T00:00:00Z"}`
	response := callApi(t, "UpdateUser", "built-in/admin", http.MethodPost, "/api/update-user?id=built-in/admin", body).Body.String()
	user, err := object.GetUser("built-in/admin")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(response, `"status": "ok"`) || user.MfaRememberDeadline != "" {
		t.Errorf("deadline %q, %.200s", user.MfaRememberDeadline, response)
	}
}

func TestOldRememberCookieStaysForgotten(t *testing.T) {
	f := newCodeFixture(t)
	organization, err := object.GetOrganization("admin/acme")
	if err != nil {
		t.Fatal(err)
	}
	organization.MfaRememberInHours = 12
	if _, err = object.UpdateOrganization("admin/acme", organization, true, "en"); err != nil {
		t.Fatal(err)
	}
	user, err := object.GetUser("acme/alice")
	if err != nil {
		t.Fatal(err)
	}
	user.MfaEmailEnabled = true
	if _, err = object.UpdateUser(user.GetId(), user, []string{"mfa_email_enabled"}, false); err != nil {
		t.Fatal(err)
	}

	pending := map[string]string{object.MfaSessionUserId: "acme/alice", object.MfaSessionTime: util.GetCurrentUnixTime()}
	remember := func() string {
		code := f.send(pending, "app-acme", MfaAuthVerification, "alice@acme.test", "")
		body, _ := json.Marshal(map[string]any{"application": "app-acme", "organization": "acme", "type": "login", "mfaType": "email", "passcode": code, "enableMfaRemember": true})
		recorder := serveWithSession(t, "Login", pending, f.addr(), http.MethodPost, "/api/login", string(body))
		for _, cookie := range recorder.Result().Cookies() {
			if cookie.Name == object.MfaRememberCookieName {
				value, err := url.QueryUnescape(cookie.Value)
				if err != nil {
					t.Fatal(err)
				}
				return value
			}
		}
		t.Fatalf("no remember cookie: %s", recorder.Body.String())
		return ""
	}
	isRemembered := func(cookie string) bool {
		user, err := object.GetUser("acme/alice")
		if err != nil {
			t.Fatal(err)
		}
		return object.IsMfaRemembered(user, cookie)
	}

	oldCookie := remember()
	if !isRemembered(oldCookie) {
		t.Fatal("the device is not remembered")
	}
	callApi(t, "SetPassword", "built-in/admin", http.MethodPost, "/api/set-password?userOwner=acme&userName=alice&newPassword=newpassword1", "")
	newCookie := remember()
	if isRemembered(oldCookie) {
		t.Error("the cookie from before the reset works again")
	}
	if !isRemembered(newCookie) {
		t.Error("the new device is not remembered")
	}
}

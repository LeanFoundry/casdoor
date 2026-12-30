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
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/util"
)

func TestRemovedMfaTypeAsksForARecoveryCode(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")
	addTestUser(t, &object.User{Owner: "lab-a", Name: "alice", PreferredMfaType: "sms", RecoveryCodes: []string{"code-1"}})
	addTestUser(t, &object.User{Owner: "lab-a", Name: "bob", PreferredMfaType: "sms"})
	body := func(name string) string {
		return fmt.Sprintf(`{"type": "login", "application": "app-lab-a", "organization": "lab-a", "username": %q, "password": "secret"}`, name)
	}

	for _, name := range []string{"alice", "bob"} {
		response, username := signinRequest(t, "Login", nil, "", "/api/login", body(name))
		if username != "" {
			t.Errorf("the password alone signed in %s: %.300s", name, response)
		}
		if name == "alice" && !strings.Contains(response, object.NextMfa) {
			t.Errorf("alice was not asked for a recovery code: %.300s", response)
		}
	}

	response, username := signinRequest(t, "Login", map[string]string{object.MfaSessionUserId: "lab-a/alice", object.MfaSessionTime: util.GetCurrentUnixTime()}, "", "/api/login", `{"type": "login", "application": "app-lab-a", "recoveryCode": "code-1"}`)
	if username != "lab-a/alice" || getTestUser(t, "lab-a/alice").PreferredMfaType != "" {
		t.Errorf("the recovery code must sign in and reset the removed factor: %.300s", response)
	}

	object.LogLostMfaUsers()

	organization := &object.Organization{MfaItems: []*object.MfaItem{{Name: "sms", Rule: "Required"}}}
	if !object.IsMfaTypeAllowed(organization, nil, object.TotpType) {
		t.Error("a list of removed types must not block setting up another one")
	}
}

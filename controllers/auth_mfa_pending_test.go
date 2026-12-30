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
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/util"
)

func TestAbandonedMfaStepDoesNotTakeOverNewSignins(t *testing.T) {
	initTestDb(t)
	session := map[string]string{object.MfaSessionUserId: "built-in/admin", object.MfaSessionTime: util.GetCurrentUnixTime()}

	response, _ := signinRequest(t, "Login", session, "", "/api/login", `{"type": "login", "application": "app-built-in", "signinMethod": "Magic link", "code": "nope"}`)
	if strings.Contains(response, "missing passcode") {
		t.Errorf("a magic link was taken as the MFA answer: %.300s", response)
	}

	session["username"] = "built-in/admin"
	response, _ = signinRequest(t, "Login", session, "", "/api/login", `{"type": "login", "application": "app-built-in"}`)
	if !strings.Contains(response, `"status": "ok"`) {
		t.Errorf("the quick sign-in was taken as the MFA answer: %.300s", response)
	}
}

func TestPendingMfaStepExpires(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")
	addTestUser(t, &object.User{Owner: "lab-a", Name: "alice", PreferredMfaType: "sms", RecoveryCodes: []string{"code-1"}})

	for _, startedAt := range []string{"", strconv.FormatInt(time.Now().Add(-16*time.Minute).UnixNano(), 10)} {
		session := map[string]string{object.MfaSessionUserId: "lab-a/alice", object.MfaSessionTime: startedAt}
		response, username := signinRequest(t, "Login", session, "", "/api/login", `{"type": "login", "application": "app-lab-a", "recoveryCode": "code-1"}`)
		if username != "" || !strings.Contains(response, "sign in again") {
			t.Errorf("an MFA step started at %q still signs in: %.300s", startedAt, response)
		}
	}
}

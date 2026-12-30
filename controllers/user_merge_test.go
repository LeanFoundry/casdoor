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
	"time"

	"github.com/LeanFoundry/door/object"
)

func TestMergeRefusesAccountWithMfa(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")
	user := addTestUser(t, &object.User{Owner: "lab-a", Name: "alice"})
	other := addTestUser(t, &object.User{Owner: "lab-a", Name: "victim", TotpSecret: "SECRET", PreferredMfaType: object.TotpType})

	pending := fmt.Sprintf(`{"userId": %q, "provider": "p", "expire": %d}`, other.GetId(), time.Now().Add(time.Minute).Unix())
	session := map[string]string{"username": user.GetId(), pendingUserMergeSession: pending}
	response, _ := signinRequest(t, "MergeUser", session, "", "/api/merge-user?type=provider", "")
	if !strings.Contains(response, "multi-factor") || getTestUser(t, other.GetId()) == nil {
		t.Errorf("merged an account with MFA: %.300s", response)
	}
}

func TestMergeKeepingOtherAppliesItsSigninRules(t *testing.T) {
	initTestDb(t)
	application := addTestApp(t, "lab-a")
	user := addTestUser(t, &object.User{Owner: "lab-a", Name: "alice"})
	other := addTestUser(t, &object.User{Owner: "lab-a", Name: "bob", Email: "bob@example.com", SignupApplication: application.Name})
	application.DisableSignin = true
	ok, err := object.UpdateApplication("admin/app-lab-a", application, true, "en", nil)
	must(t, ok, err)
	err = object.AddToVerificationRecord(user, &object.Provider{Name: "p"}, "lab-a", "192.0.2.1", object.VerifyTypeEmail, object.ResetPurpose, "bob@example.com", "123456")
	if err != nil {
		t.Fatal(err)
	}

	url := "/api/merge-user?type=email&dest=bob%40example.com&code=123456&keep=other"
	response, username := signinRequest(t, "MergeUser", map[string]string{"username": user.GetId()}, "", url, "")
	if username == other.GetId() || !strings.Contains(response, "disabled users to signin") || getTestUser(t, user.GetId()) == nil {
		t.Errorf("signed in as %q: %.300s", username, response)
	}
}

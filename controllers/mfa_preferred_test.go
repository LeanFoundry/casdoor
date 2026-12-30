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
	"net/url"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestPreferredMfaMustBeAnEnabledType(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")
	user := addTestUser(t, &object.User{Owner: "lab-a", Name: "alice", TotpSecret: "SECRET", PreferredMfaType: object.TotpType})

	for _, mfaType := range []string{"", object.EmailType, "sms"} {
		query := url.Values{"owner": {"lab-a"}, "name": {"alice"}, "mfaType": {mfaType}}
		response := callApi(t, "SetPreferredMfa", user.GetId(), "GET", "/api/set-preferred-mfa?"+query.Encode(), "").Body.String()
		if !strings.Contains(response, `"status": "error"`) || getTestUser(t, user.GetId()).PreferredMfaType != object.TotpType {
			t.Errorf("%q was accepted: %.300s", mfaType, response)
		}
	}

	// an account that already lost its preferred type still has a second factor
	if !(&object.User{TotpSecret: "SECRET"}).IsMfaEnabled() || !(&object.User{MfaEmailEnabled: true}).IsMfaEnabled() {
		t.Error("enabled factors count without a preferred type")
	}
}

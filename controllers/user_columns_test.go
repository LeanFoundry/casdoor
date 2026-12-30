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
	"net/http"
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestUpdateUserAccountColumns(t *testing.T) {
	initUserTest(t)

	body := `{"owner":"org1","name":"me","managedAccounts":[{"application":"app1","username":"u"}],"mfaAccounts":[{"accountName":"a"}]}`
	response := callApi(t, "UpdateUser", "org1/me", http.MethodPost, "/api/update-user?id=org1/me&columns=managedAccounts,mfaAccounts", body).Body.String()
	if !strings.Contains(response, `"status": "ok"`) {
		t.Fatalf("update-user: %.300s", response)
	}
	user, err := object.GetUser("org1/me")
	if err != nil {
		t.Fatal(err)
	}
	if len(user.ManagedAccounts) != 1 || len(user.MfaAccounts) != 1 {
		t.Errorf("managed accounts = %v, MFA accounts = %v", user.ManagedAccounts, user.MfaAccounts)
	}
}

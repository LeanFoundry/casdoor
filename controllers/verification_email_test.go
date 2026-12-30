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

func TestResetEmailToTheSameAddress(t *testing.T) {
	initUserTest(t)
	user, err := object.GetUser("org1/me")
	if err != nil {
		t.Fatal(err)
	}
	// a row saved before emails were lower cased
	if _, err = object.SetUserField(user, "email", "Me@x.com"); err != nil {
		t.Fatal(err)
	}
	user, err = object.GetUser("org1/me")
	if err != nil || user.Email != "Me@x.com" {
		t.Fatalf("user = %v, %v, want the mixed case email", user, err)
	}
	if err = object.AddToVerificationRecord(user, &object.Provider{Name: "p"}, user.Owner, "192.0.2.1", object.VerifyTypeEmail, object.ResetPurpose, "me@x.com", "123456"); err != nil {
		t.Fatal(err)
	}

	response := callApi(t, "ResetEmailOrPhone", "org1/me", http.MethodPost, "/api/reset-email-or-phone?type=email&dest=me@x.com&code=123456", "").Body.String()
	if !strings.Contains(response, `"status": "ok"`) {
		t.Errorf("reset-email-or-phone: %.300s", response)
	}
}

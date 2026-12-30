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
	"testing"

	"github.com/LeanFoundry/door/form"
)

func TestCombinedEmailOrPhoneSignupItem(t *testing.T) {
	initTestDb(t)

	for _, itemName := range []string{"Email or Phone", "Phone or Email"} {
		application := &Application{SignupItems: []*SignupItem{{Name: itemName, Visible: true, Required: true}}}
		authForm := &form.AuthForm{Email: "a@example.com", EmailCode: "123456"}

		application.ClearHiddenSignupFields(authForm)

		if authForm.Email != "a@example.com" || authForm.EmailCode != "123456" {
			t.Errorf("%s: the email or its code was dropped: %q %q", itemName, authForm.Email, authForm.EmailCode)
		}
		if !application.IsSignupFieldVisible("Email") {
			t.Errorf("%s: the email field is not visible", itemName)
		}
		if msg := CheckUserSignup(application, &Organization{Name: "built-in"}, &form.AuthForm{}, "en"); msg == "" {
			t.Errorf("%s: a required empty email was accepted", itemName)
		}
	}
}

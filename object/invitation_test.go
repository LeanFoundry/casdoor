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
)

func TestInvitationBindingWithOptionalEmail(t *testing.T) {
	initTestDb(t)
	invitation := &Invitation{Code: "c", Quota: 5, State: "Active", Email: "Bob@example.com", Username: "bob"}

	application := &Application{SignupItems: []*SignupItem{{Name: "Username", Visible: true}}}
	for _, test := range []struct {
		username, email string
		want            bool
	}{
		{"bob", "bob@example.com", true},
		{"bob", "someone@else.com", false},
		{"bob", "", false},
		{"eve", "bob@example.com", false},
	} {
		got, msg := invitation.IsInvitationCodeValid(application, "c", test.username, test.email, "en")
		if got != test.want {
			t.Errorf("username %q, email %q: valid = %v (%s)", test.username, test.email, got, msg)
		}
	}

	// a form without a username field can't name the invited one
	application.SignupItems[0].Visible = false
	if got, msg := invitation.IsInvitationCodeValid(application, "c", "", "bob@example.com", "en"); !got {
		t.Errorf("hidden username field: %s", msg)
	}
}

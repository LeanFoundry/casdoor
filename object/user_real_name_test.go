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

func TestCheckPermissionForRealName(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")

	for _, test := range []struct {
		verified, admin, pass bool
	}{
		{false, false, true},
		{true, false, false},
		{true, true, true},
	} {
		oldUser := &User{Owner: "org1", Name: "me", RealName: "Old", IsVerified: test.verified}
		newUser := *oldUser
		newUser.RealName = "New"
		if pass, msg := CheckPermissionForUpdateUser(oldUser, &newUser, test.admin, true, "en"); pass != test.pass {
			t.Errorf("verified %v, admin %v: pass = %v (%s)", test.verified, test.admin, pass, msg)
		}
	}
}

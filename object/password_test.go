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
	"strings"
	"testing"
)

func TestLongBcryptPasswordIsRefused(t *testing.T) {
	initTestDb(t)
	organization := newTestOrganization(t, &Organization{Name: "acme", PasswordType: "bcrypt"})
	long := strings.Repeat("a", 73)
	addTestUser(t, "acme", "alice", "secret123")

	if CheckPasswordComplexityByOrg(organization, long, "en") == "" || CheckPasswordComplexityByOrg(organization, long[:72], "en") != "" {
		t.Error("the rules must allow 72 bytes and refuse 73")
	}
	if _, err := AddUser(&User{Owner: "acme", Name: "bob", Password: long, SignupApplication: "app-acme"}, "en"); err == nil {
		t.Error("a user was saved with a password that bcrypt can't hash")
	}
	if _, err := AddOrganization(&Organization{Owner: "admin", Name: "other", MasterPassword: long}); err == nil {
		t.Error("a master password was saved that bcrypt can't hash")
	}
}

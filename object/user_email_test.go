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

	"github.com/xorm-io/core"
)

func TestEmailIgnoresCase(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")
	addGroupTestUser(t, &User{Owner: "org1", Name: "bob", Email: "Bob@Example.com"})

	stored, _ := getUser("org1", "bob")
	if stored.Email != "bob@example.com" {
		t.Errorf("stored email = %s", stored.Email)
	}

	// a row written before emails were stored in lower case
	if _, err := ormer.Engine.ID([]interface{}{"org1", "bob"}).Cols("email").Update(&User{Email: "Bob@Example.com"}); err != nil {
		t.Fatal(err)
	}
	for _, typed := range []string{"bob@example.com", "BOB@example.com", "Bob@Example.com"} {
		for name, lookup := range map[string]func() (*User, error){
			"GetUserByFields": func() (*User, error) { return GetUserByFields("org1", typed) },
			"GetUserByField":  func() (*User, error) { return GetUserByField("org1", "email", typed) },
			"GetUserByEmail":  func() (*User, error) { return GetUserByEmail("org1", typed) },
		} {
			user, err := lookup()
			if err != nil || user == nil || user.Name != "bob" {
				t.Errorf("%s(%s) = %v, %v", name, typed, user, err)
			}
		}
	}
	other := &User{Owner: "org1", Name: "carol", Email: "bob@example.com"}
	if msg := CheckUpdateUser(&User{}, other, "en"); msg == "" {
		t.Errorf("a duplicate email in another case was accepted")
	}

	// the owner of the row can still save it, the email stays as it is
	bob, _ := getUser("org1", "bob")
	changed := *bob
	changed.Email = "BOB@Example.com"
	if msg := CheckUpdateUser(bob, &changed, "en"); msg != "" {
		t.Errorf("changing the case of the own email: %s", msg)
	}
	changed.Email = bob.Email
	changed.DisplayName = "Bob"
	if _, err := UpdateUser("org1/bob", &changed, nil, true); err != nil {
		t.Fatal(err)
	}
	if stored, _ = getUser("org1", "bob"); stored.Email != "Bob@Example.com" {
		t.Errorf("an unchanged email was rewritten to %s", stored.Email)
	}
	changed.Email = "New@Example.com"
	if _, err := UpdateUser("org1/bob", &changed, nil, true); err != nil {
		t.Fatal(err)
	}
	if stored, _ = getUser("org1", "bob"); stored.Email != "new@example.com" {
		t.Errorf("a changed email was stored as %s", stored.Email)
	}

	// two rows differing only in case: the exact one wins
	addGroupTestUser(t, &User{Owner: "org1", Name: "dan"})
	if _, err := ormer.Engine.ID([]interface{}{"org1", "dan"}).Cols("email").Update(&User{Email: "New@example.com"}); err != nil {
		t.Fatal(err)
	}
	for typed, want := range map[string]string{"new@example.com": "bob", "New@example.com": "dan"} {
		if user, err := GetUserByFields("org1", typed); err != nil || user == nil || user.Name != want {
			t.Errorf("GetUserByFields(%s) = %v, %v, want %s", typed, user, err, want)
		}
	}
}

func TestEmailLookupPrefersTheLowerCaseRow(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")
	for name, email := range map[string]string{"admincreated": "Bob@x.com", "bob": "bob@x.com"} {
		addGroupTestUser(t, &User{Owner: "org1", Name: name})
		if _, err := ormer.Engine.ID(core.PK{"org1", name}).Cols("email").Update(&User{Email: email}); err != nil {
			t.Fatal(err)
		}
	}

	for typed, want := range map[string]string{"Bob@x.com": "admincreated", "bob@x.com": "bob", "BOB@X.COM": "bob"} {
		user, err := GetUserByField("org1", "email", typed)
		if err != nil || user == nil || user.Name != want {
			t.Errorf("%s found %v, %v, want %s", typed, user, err, want)
		}
	}
}

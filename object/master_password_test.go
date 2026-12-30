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

	"github.com/LeanFoundry/door/cred"
	"github.com/xorm-io/core"
)

func newTestOrganization(t *testing.T, organization *Organization) *Organization {
	t.Helper()

	organization.Owner = "admin"
	_, err := AddOrganization(organization)
	if err != nil {
		t.Fatal(err)
	}
	organization, err = getOrganization("admin", organization.Name)
	if err != nil {
		t.Fatal(err)
	}
	return organization
}

func addTestUser(t *testing.T, owner string, name string, password string) *User {
	t.Helper()

	_, err := AddApplication(&Application{Name: "app-" + owner, Organization: owner}, "en")
	if err != nil {
		t.Fatal(err)
	}
	_, err = AddUser(&User{Owner: owner, Name: name, Password: password, SignupApplication: "app-" + owner}, "en")
	if err != nil {
		t.Fatal(err)
	}
	user, err := GetUser(owner + "/" + name)
	if err != nil || user == nil {
		t.Fatal(err)
	}
	return user
}

func TestMasterPasswordHashIsNotAPassword(t *testing.T) {
	initTestDb(t)
	organization := newTestOrganization(t, &Organization{Name: "acme", PasswordType: "bcrypt", MasterPassword: "master-pw", DefaultPassword: "default-pw", MasterVerificationCode: "999999"})
	user := addTestUser(t, "acme", "alice", "secret123")

	if err := CheckPassword(user, "master-pw", "en"); err != nil {
		t.Errorf("master password: %v", err)
	}
	if err := CheckPassword(user, organization.MasterPassword, "en"); err == nil {
		t.Error("the stored hash of the master password signed in")
	}

	application, err := GetApplication("admin/app-acme")
	if err != nil {
		t.Fatal(err)
	}
	for name, masked := range map[string]*Application{"one": GetMaskedApplication(application, "built-in/admin"), "list": GetMaskedApplications([]*Application{application}, "built-in/admin")[0]} {
		org := masked.OrganizationObj
		if org.MasterPassword != "***" || org.DefaultPassword != "***" || org.MasterVerificationCode != "***" {
			t.Errorf("%s: the organization's secrets are returned: %q %q %q", name, org.MasterPassword, org.DefaultPassword, org.MasterVerificationCode)
		}
	}
}

func TestMasterPasswordWithMaskedSalt(t *testing.T) {
	initTestDb(t)
	organization := newTestOrganization(t, &Organization{Name: "acme", PasswordType: "md5-salt", PasswordSalt: "salt"})
	user := addTestUser(t, "acme", "alice", "secret123")

	organization.PasswordSalt = "***"
	organization.MasterPassword = "master-pw"
	_, err := UpdateOrganization("admin/acme", organization, false, "en")
	if err != nil {
		t.Fatal(err)
	}

	if err = CheckPassword(user, "master-pw", "en"); err != nil {
		t.Errorf("master password: %v", err)
	}
	stored, err := getOrganization("admin", "acme")
	if err != nil || stored.PasswordSalt != "salt" {
		t.Errorf("the salt changed: %v %v", stored.PasswordSalt, err)
	}
}

func TestUnhashedMasterPasswordStillSignsIn(t *testing.T) {
	initTestDb(t)
	newTestOrganization(t, &Organization{Name: "acme", PasswordType: "plain"})
	user := addTestUser(t, "acme", "alice", "secret123")
	bcryptHash := cred.GetCredManager("bcrypt").GetHashedPassword("master-pw", "")
	md5Hash := cred.GetCredManager("md5-salt").GetHashedPassword("master-pw", "")

	check := func(organizationType string, userType string, stored string, password string, ok bool) {
		t.Helper()
		_, err := ormer.Engine.ID(core.PK{"admin", "acme"}).Cols("password_type", "master_password").Update(&Organization{PasswordType: organizationType, MasterPassword: stored})
		if err != nil {
			t.Fatal(err)
		}
		user.PasswordType = userType
		user.Password = cred.GetCredManager(userType).GetHashedPassword("secret123", "")
		user.SigninWrongTimes = 0
		if _, err = updateUser(user.GetId(), user, []string{"password", "password_type", "signin_wrong_times"}); err != nil {
			t.Fatal(err)
		}
		if err = CheckPassword(user, password, "en"); (err == nil) != ok {
			t.Errorf("organization %q, user %q, %q: %v", organizationType, userType, password, err)
		}
	}

	check("plain", "bcrypt", "master-pw", "master-pw", true)
	check("", "bcrypt", "master-pw", "master-pw", true)
	check("bcrypt", "bcrypt", "master-pw", "master-pw", true)
	check("md5-salt", "md5-salt", "master-pw", "master-pw", true)
	check("plain", "plain", bcryptHash, bcryptHash, false)
	check("plain", "bcrypt", bcryptHash, bcryptHash, false)
	check("bcrypt", "bcrypt", md5Hash, md5Hash, false)
}

func TestRefusedMasterPasswordDoesNotRenameTheOrganization(t *testing.T) {
	initTestDb(t)
	organization := &Organization{Owner: "admin", Name: "acme", PasswordType: "bcrypt"}
	if _, err := AddOrganization(organization); err != nil {
		t.Fatal(err)
	}

	organization.Name = "acme2"
	organization.MasterPassword = strings.Repeat("x", 73)
	if _, err := UpdateOrganization("admin/acme", organization, true, "en"); err == nil {
		t.Fatal("a master password of 73 bytes was accepted for bcrypt")
	}
	if stored, err := getOrganization("admin", "acme"); err != nil || stored == nil {
		t.Errorf("the refused save renamed the organization: %v, %v", stored, err)
	}
}

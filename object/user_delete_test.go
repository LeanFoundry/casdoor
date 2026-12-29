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

// addTestOrg creates an organization with one application, both named after the arguments.
func addTestOrg(t *testing.T, name string) *Application {
	t.Helper()

	_, err := AddOrganization(&Organization{Owner: "admin", Name: name, PasswordType: "plain", AccountItems: GetDefaultAccountItems()})
	if err != nil {
		t.Fatal(err)
	}
	application := &Application{Name: "app-" + name, Organization: name}
	_, err = AddApplication(application, "en")
	if err != nil {
		t.Fatal(err)
	}
	return application
}

func addGroupTestUser(t *testing.T, user *User) {
	t.Helper()

	if _, err := AddUser(user, "en"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteUserRemovesReferences(t *testing.T) {
	initTestDb(t)
	application := addTestOrg(t, "org1")
	addGroupTestUser(t, &User{Owner: "org1", Name: "gone"})
	addGroupTestUser(t, &User{Owner: "org1", Name: "stays"})
	ids := []string{"org1/gone", "org1/stays"}

	if _, err := AddRole(&Role{Owner: "org1", Name: "direct", Users: ids, IsEnabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := AddPermission(&Permission{Owner: "org1", Name: "perm", Users: ids, Resources: []string{"r"}, Actions: []string{"Read"}, Effect: "Allow", IsEnabled: true, State: "Approved"}); err != nil {
		t.Fatal(err)
	}
	application.ExternalUsers = ids
	if _, err := ormer.Engine.ID([]interface{}{"admin", application.Name}).Cols("external_users").Update(application); err != nil {
		t.Fatal(err)
	}

	if _, err := DeleteUser(&User{Owner: "org1", Name: "gone"}); err != nil {
		t.Fatal(err)
	}

	role, _ := getRole("org1", "direct")
	permission, _ := getPermission("org1", "perm")
	application, _ = getApplication("admin", application.Name)
	for place, got := range map[string][]string{"role": role.Users, "permission": permission.Users, "application": application.ExternalUsers} {
		if len(got) != 1 || got[0] != "org1/stays" {
			t.Errorf("%s users = %v, want only org1/stays", place, got)
		}
	}
	for _, policy := range getPolicies(permission) {
		if policy[0] == "org1/gone" {
			t.Errorf("policy of the deleted user is left: %v", policy)
		}
	}
	enforcer, err := getPermissionEnforcer(permission)
	if err != nil {
		t.Fatal(err)
	}
	if allowed, _ := enforcer.Enforce("org1/gone", "r", "Read"); allowed {
		t.Errorf("the deleted user is still allowed")
	}
}

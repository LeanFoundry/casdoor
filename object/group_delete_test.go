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

func TestDeleteGroupRemovesReferences(t *testing.T) {
	initTestDb(t)
	application := addTestOrg(t, "org1")
	addTestGroup(t, "org1", "admins")
	addTestGroup(t, "org1", "other")
	ids := []string{"org1/admins", "org1/other"}

	if _, err := AddRole(&Role{Owner: "org1", Name: "boss", Groups: ids, IsEnabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := AddPermission(&Permission{Owner: "org1", Name: "perm", Groups: ids, Resources: []string{"r"}, Actions: []string{"Read"}, Effect: "Allow", IsEnabled: true, State: "Approved"}); err != nil {
		t.Fatal(err)
	}
	application.DefaultGroup = "org1/admins"
	application.ExternalGroups = ids
	application.Providers = []*ProviderItem{{Name: "p", SignupGroup: "org1/admins"}}
	if _, err := ormer.Engine.ID([]interface{}{"admin", application.Name}).Cols("default_group", "external_groups", "providers").Update(application); err != nil {
		t.Fatal(err)
	}
	if _, err := AddInvitation(&Invitation{Owner: "org1", Name: "inv", Code: "c", DefaultCode: "c", SignupGroup: "org1/admins"}, "en"); err != nil {
		t.Fatal(err)
	}

	finishes(t, func() error {
		_, err := DeleteGroup(&Group{Owner: "org1", Name: "admins"})
		return err
	})

	role, _ := getRole("org1", "boss")
	permission, _ := getPermission("org1", "perm")
	application, _ = getApplication("admin", application.Name)
	invitation, _ := getInvitation("org1", "inv")
	for place, got := range map[string][]string{"role": role.Groups, "permission": permission.Groups, "external groups": application.ExternalGroups} {
		if len(got) != 1 || got[0] != "org1/other" {
			t.Errorf("%s = %v, want only org1/other", place, got)
		}
	}
	if application.DefaultGroup != "" || application.Providers[0].SignupGroup != "" || invitation.SignupGroup != "" {
		t.Errorf("default group %q, provider group %q, invitation group %q, want none", application.DefaultGroup, application.Providers[0].SignupGroup, invitation.SignupGroup)
	}
	for _, policy := range getPolicies(permission) {
		if policy[0] == getPermissionGroupSubject("org1", "org1/admins") {
			t.Errorf("a policy of the deleted group is left: %v", policy)
		}
	}
	enforcer, err := getPermissionEnforcer(permission)
	if err != nil {
		t.Fatal(err)
	}
	for _, policy := range enforcer.GetPolicy() {
		if policy[0] == getPermissionGroupSubject("org1", "org1/admins") {
			t.Errorf("a stored policy of the deleted group is left: %v", policy)
		}
	}
}

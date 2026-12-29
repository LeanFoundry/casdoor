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

func TestRenameGroupKeepsReferences(t *testing.T) {
	initTestDb(t)
	application := addTestOrg(t, "org1")
	addTestGroup(t, "org1", "admins")
	addTestGroup(t, "org1", "other")
	ids := []string{"org1/admins"}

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

	// a rename to a name that is taken must change nothing
	if _, err := UpdateGroup("org1/admins", &Group{Owner: "org1", Name: "other", ParentId: "org1", IsTopGroup: true}, true, "en"); err == nil {
		t.Errorf("renaming to an existing group succeeded")
	}
	role, _ := getRole("org1", "boss")
	if len(role.Groups) != 1 || role.Groups[0] != "org1/admins" {
		t.Errorf("role groups after a failed rename = %v", role.Groups)
	}

	finishes(t, func() error {
		_, err := UpdateGroup("org1/admins", &Group{Owner: "org1", Name: "bosses", ParentId: "org1", IsTopGroup: true}, true, "en")
		return err
	})

	role, _ = getRole("org1", "boss")
	permission, _ := getPermission("org1", "perm")
	application = &Application{Owner: "admin", Name: application.Name}
	if _, err := ormer.Engine.Get(application); err != nil {
		t.Fatal(err)
	}
	invitation, _ := getInvitation("org1", "inv")
	got := map[string]string{"default group": application.DefaultGroup, "sign-up group": invitation.SignupGroup, "provider": application.Providers[0].SignupGroup}
	for place, values := range map[string][]string{"role": role.Groups, "permission": permission.Groups, "external group": application.ExternalGroups} {
		if len(values) == 1 {
			got[place] = values[0]
		} else {
			got[place] = ""
		}
	}
	for place, value := range got {
		if value != "org1/bosses" {
			t.Errorf("%s = %q, want org1/bosses", place, value)
		}
	}
}

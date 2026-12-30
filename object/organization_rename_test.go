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

	"github.com/LeanFoundry/door/util"
)

func addTestOrganization(t *testing.T, name string) {
	t.Helper()
	_, err := AddOrganization(&Organization{Owner: "admin", Name: name, PasswordType: "plain"})
	mustSucceed(t, err)
}

func addFixtureUser(t *testing.T, owner string, name string) {
	t.Helper()
	_, err := ormer.Engine.Insert(&User{Owner: owner, Name: name, Id: util.GenerateId()})
	mustSucceed(t, err)
}

func addTestPermission(t *testing.T, owner string, user string, resource string) {
	t.Helper()
	_, err := AddPermission(&Permission{Owner: owner, Name: "perm", Users: []string{user}, Resources: []string{resource}, ResourceType: "Application", Actions: []string{"Read"}, Effect: "Allow", IsEnabled: true, State: "Approved"})
	mustSucceed(t, err)
}

func assertEnforce(t *testing.T, permissionId string, user string, resource string) {
	t.Helper()
	permission, err := GetPermission(permissionId)
	mustSucceed(t, err)
	if permission == nil {
		t.Fatalf("the permission %s is missing", permissionId)
	}
	allowed, err := Enforce(permission, []interface{}{user, resource, "Read"})
	mustSucceed(t, err)
	if !allowed {
		t.Errorf("%s may not read %s any more", user, resource)
	}
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func assertCount(t *testing.T, bean interface{}, want int64) {
	t.Helper()
	count, err := ormer.Engine.Count(bean)
	mustSucceed(t, err)
	if count != want {
		t.Errorf("%T %+v: %d rows, want %d", bean, bean, count, want)
	}
}

func TestRenameOrganizationToExistingName(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "orgb")
	addTestOrganization(t, "orgz")
	addFixtureUser(t, "orgz", "alice")

	for _, newName := range []string{"orgb", "built-in"} {
		organization, err := getOrganization("admin", "orgz")
		mustSucceed(t, err)
		organization.Name = newName

		if _, err = UpdateOrganization("admin/orgz", organization, true, "en"); err == nil {
			t.Errorf("renaming to %s succeeded", newName)
		}
		assertCount(t, &User{Owner: "orgz"}, 1)
	}
}

func TestRenameOrganizationRewritesReferences(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "orga")
	_, err := ormer.Engine.Insert(
		&Group{Owner: "orga", Name: "dev", ParentId: "orga", IsTopGroup: true},
		&Invitation{Owner: "orga", Name: "invitation", SignupGroup: "orga/dev"},
		&Application{Owner: "admin", Name: "own", Organization: "orga", ClientId: "c1", DefaultGroup: "orga/dev", Providers: []*ProviderItem{{Name: "p", SignupGroup: "orga/dev"}}},
		&Application{Owner: "admin", Name: "other", Organization: "built-in", ClientId: "c2", ExternalUsers: []string{"orga/alice"}, ExternalGroups: []string{"orga/dev"}},
	)
	mustSucceed(t, err)

	organization, err := getOrganization("admin", "orga")
	mustSucceed(t, err)
	organization.Name = "orgz"
	_, err = UpdateOrganization("admin/orga", organization, true, "en")
	mustSucceed(t, err)

	assertCount(t, &Group{Owner: "orgz", ParentId: "orgz"}, 1)
	assertCount(t, &Invitation{Owner: "orgz", SignupGroup: "orgz/dev"}, 1)
	own, other := &Application{Owner: "admin", Name: "own"}, &Application{Owner: "admin", Name: "other"}
	for _, application := range []*Application{own, other} {
		_, err = ormer.Engine.Get(application)
		mustSucceed(t, err)
	}
	if own.DefaultGroup != "orgz/dev" || own.Providers[0].SignupGroup != "orgz/dev" {
		t.Errorf("the groups of the application: %q %q", own.DefaultGroup, own.Providers[0].SignupGroup)
	}
	if other.ExternalUsers[0] != "orgz/alice" || other.ExternalGroups[0] != "orgz/dev" {
		t.Errorf("the external members: %v %v", other.ExternalUsers, other.ExternalGroups)
	}
}

func TestRenameOrganizationMovesItsObjects(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "orga")
	addFixtureUser(t, "orga", "alice")
	addTestPermission(t, "orga", "orga/alice", "app-a")
	_, err := ormer.Engine.Insert(
		&Provider{Owner: "orga", Name: "p_orga"},
		&Cert{Owner: "orga", Name: "cert_orga"},
		&Invitation{Owner: "orga", Name: "invitation"},
		&Key{Owner: "orga", Name: "key", Organization: "orga"},
		&Session{Owner: "orga", Name: "alice", Application: "app-a"},
		&SamlSession{Owner: "orga", Name: "alice", SessionIndex: "1"},
		&ThirdPartyLink{Owner: "orga", UserName: "alice", ProviderName: "p_orga", ProviderId: "1"},
		&MagicLink{Owner: "orga", Name: "link"},
		&VerificationRecord{Owner: "orga", Name: "code", User: "orga/alice"},
	)
	mustSucceed(t, err)

	organization, err := getOrganization("admin", "orga")
	mustSucceed(t, err)
	organization.Name = "orgz"
	organization.DisplayName = "Z"
	affected, err := UpdateOrganization("admin/orga", organization, true, "en")
	mustSucceed(t, err)
	if !affected {
		t.Fatal("the organization was not updated")
	}

	renamed, err := getOrganization("admin", "orgz")
	mustSucceed(t, err)
	if renamed == nil || renamed.DisplayName != "Z" {
		t.Fatalf("the renamed organization: %+v", renamed)
	}
	for _, bean := range []interface{}{
		&Provider{Owner: "orgz"}, &Cert{Owner: "orgz"}, &Invitation{Owner: "orgz"}, &Key{Owner: "orgz", Organization: "orgz"},
		&Session{Owner: "orgz"}, &SamlSession{Owner: "orgz"}, &ThirdPartyLink{Owner: "orgz"}, &MagicLink{Owner: "orgz"},
		&VerificationRecord{Owner: "orgz", User: "orgz/alice"},
	} {
		assertCount(t, bean, 1)
	}
	assertEnforce(t, "orgz/perm", "orgz/alice", "app-a")
}

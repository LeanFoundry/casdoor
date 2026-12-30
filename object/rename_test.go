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
	"time"

	"github.com/LeanFoundry/door/util"
)

// finishes fails the test when fn doesn't return, a rename that writes through two connections hangs on SQLite.
func finishes(t *testing.T, fn func() error) {
	t.Helper()

	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the rename doesn't return")
	}
}

func addTestGroup(t *testing.T, owner string, name string) {
	t.Helper()

	if _, err := AddGroup(&Group{Owner: owner, Name: name, ParentId: owner, IsTopGroup: true}); err != nil {
		t.Fatal(err)
	}
}

func checkMember(t *testing.T, userId string, groupId string) {
	t.Helper()

	user, err := GetUser(userId)
	if err != nil || user == nil {
		t.Fatalf("GetUser(%s) = %v, %v", userId, user, err)
	}
	if !util.InSlice(user.Groups, groupId) {
		t.Errorf("groups of %s = %v, want %s", userId, user.Groups, groupId)
	}
	members, err := userEnforcer.GetAllUsersByGroup(groupId)
	if err != nil || !util.InSlice(members, userId) {
		t.Errorf("members of %s = %v, %v, want %s", groupId, members, err, userId)
	}
}

func TestRenameWithGroupMembers(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")
	addTestGroup(t, "org1", "staff")
	addGroupTestUser(t, &User{Owner: "org1", Name: "alice", Groups: []string{"org1/staff"}})

	finishes(t, func() error {
		_, err := UpdateGroup("org1/staff", &Group{Owner: "org1", Name: "crew", ParentId: "org1", IsTopGroup: true}, true, "en")
		return err
	})
	checkMember(t, "org1/alice", "org1/crew")

	finishes(t, func() error {
		user, err := GetUser("org1/alice")
		if err != nil {
			return err
		}
		user.Name = "bob"
		_, err = UpdateUser("org1/alice", user, nil, true)
		return err
	})
	checkMember(t, "org1/bob", "org1/crew")

	finishes(t, func() error {
		organization, err := getOrganization("admin", "org1")
		if err != nil {
			return err
		}
		organization.Name = "org2"
		_, err = UpdateOrganization("admin/org1", organization, true, "en")
		return err
	})
	checkMember(t, "org2/bob", "org2/crew")
}

func TestRenameUserKeepsReferences(t *testing.T) {
	initTestDb(t)
	application := addTestOrg(t, "org1")
	addGroupTestUser(t, &User{Owner: "org1", Name: "alice"})
	permission := &Permission{Owner: "org1", Name: "perm", Users: []string{"org1/alice"}, Resources: []string{"r"}, Actions: []string{"Read"}, Effect: "Allow", IsEnabled: true, State: "Approved"}
	if _, err := AddPermission(permission); err != nil {
		t.Fatal(err)
	}
	application.ExternalUsers = []string{"org1/alice"}
	if _, err := ormer.Engine.ID([]interface{}{"admin", application.Name}).Cols("external_users").Update(application); err != nil {
		t.Fatal(err)
	}
	allowed := func(userId string) bool {
		enforcer, err := getPermissionEnforcer(permission)
		if err != nil {
			t.Fatal(err)
		}
		result, err := enforcer.Enforce(userId, "r", "Read")
		if err != nil {
			t.Fatal(err)
		}
		return result
	}

	finishes(t, func() error {
		user, err := GetUser("org1/alice")
		if err != nil {
			return err
		}
		user.Name = "bob"
		_, err = UpdateUser("org1/alice", user, []string{"name"}, true)
		return err
	})

	application, _ = getApplication("admin", application.Name)
	if len(application.ExternalUsers) != 1 || application.ExternalUsers[0] != "org1/bob" {
		t.Errorf("external users = %v, want org1/bob", application.ExternalUsers)
	}
	if allowed("org1/alice") || !allowed("org1/bob") {
		t.Errorf("allowed: alice = %v, bob = %v, want only bob", allowed("org1/alice"), allowed("org1/bob"))
	}

	if _, err := DeleteUser(&User{Owner: "org1", Name: "bob"}); err != nil {
		t.Fatal(err)
	}
	if allowed("org1/alice") || allowed("org1/bob") {
		t.Errorf("a policy of the deleted user is left")
	}
}

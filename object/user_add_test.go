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

func TestFailedAddUserLeavesNoGroupBindings(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")
	addTestGroup(t, "org1", "staff")
	addTestGroup(t, "org1", "empty")
	addGroupTestUser(t, &User{Owner: "org1", Name: "alice", Groups: []string{"org1/staff"}})

	// the insert fails on the duplicate name
	if _, err := AddUser(&User{Owner: "org1", Name: "alice", Groups: []string{"org1/empty"}}, "en"); err == nil {
		t.Fatal("a second org1/alice was added")
	}
	checkMember(t, "org1/alice", "org1/staff")
	if count, err := GetGroupUserCount("org1/empty", "", ""); err != nil || count != 0 {
		t.Errorf("members of org1/empty = %d, %v", count, err)
	}
}

func TestAddUserKeepsAcceptedNames(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")

	for name, kept := range map[string]bool{"john doe": true, "user+tag": true, "o'brien@example.com": true, "first.last-": true, "a/b": false, "-leading": false} {
		user := &User{Owner: "org1", Name: name}
		addGroupTestUser(t, user)
		if (user.Name == name) != kept {
			t.Errorf("name %q became %q", name, user.Name)
		}
	}
}

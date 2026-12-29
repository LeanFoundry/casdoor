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

import "testing"

func TestSearchGroupUsers(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")
	addTestGroup(t, "org1", "staff")
	addGroupTestUser(t, &User{Owner: "org1", Name: "alice", Email: "alice@example.com", Groups: []string{"org1/staff"}})

	count, err := GetGroupUserCount("org1/staff", "email", "alice")
	if err != nil || count != 1 {
		t.Errorf("GetGroupUserCount() = %d, %v", count, err)
	}
	users, err := GetPaginationGroupUsers("org1/staff", 0, 10, "email", "alice", "email", "ascend")
	if err != nil || len(users) != 1 {
		t.Errorf("GetPaginationGroupUsers() = %v, %v", users, err)
	}
}

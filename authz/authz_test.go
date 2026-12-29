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

package authz

import (
	"path/filepath"
	"testing"

	"github.com/casdoor/casdoor/object"
	"github.com/casdoor/casdoor/util"
)

func initTestDb(t *testing.T) {
	t.Helper()
	t.Setenv("driverName", "sqlite")
	t.Setenv("dataSourceName", "file:"+filepath.Join(t.TempDir(), "casdoor.db")+"?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	object.InitConfig()
	object.InitDb()
	object.InitUserManager()
}

func TestOnlyAdminsWriteSessionRows(t *testing.T) {
	initTestDb(t)
	InitApi()

	if _, err := object.AddOrganization(&object.Organization{Owner: "admin", Name: "org"}); err != nil {
		t.Fatal(err)
	}
	if _, err := object.AddApplication(&object.Application{Name: "app-org", Organization: "org"}, "en"); err != nil {
		t.Fatal(err)
	}
	for _, user := range []*object.User{{Owner: "org", Name: "alice"}, {Owner: "org", Name: "boss", IsAdmin: true}} {
		if _, err := object.AddUser(user, "en"); err != nil {
			t.Fatal(err)
		}
	}

	for _, test := range []struct {
		subject string
		urlPath string
		row     string
		want    bool
	}{
		{"org/alice", "/api/add-session", "org/alice", false},
		{"org/alice", "/api/update-session", "org/alice", false},
		{"org/alice", "/api/delete-session", "org/alice", true},
		{"org/boss", "/api/add-session", "org/boss", false},
		{"org/boss", "/api/update-session", "org/boss", false},
		{"org/boss", "/api/delete-session", "org/boss", true},
		{"org/boss", "/api/add-session", "org/alice", true},
		{"org/boss", "/api/update-session", "org/alice", true},
		{"built-in/admin", "/api/update-session", "built-in/admin", false},
		{"built-in/admin", "/api/update-session", "org/alice", true},
	} {
		subOwner, subName := util.GetOwnerAndNameFromIdNoCheck(test.subject)
		objOwner, objName := util.GetOwnerAndNameFromIdNoCheck(test.row)
		got, err := IsAllowed(subOwner, subName, "POST", test.urlPath, objOwner, objName)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("%s %s of %s: allowed = %v, want %v", test.subject, test.urlPath, test.row, got, test.want)
		}
	}
}

func TestForbiddenUserIsNotAllowed(t *testing.T) {
	initTestDb(t)

	ok, err := object.UpdateUser("built-in/admin", &object.User{Owner: "built-in", Name: "admin", IsForbidden: true}, []string{"is_forbidden"}, true)
	if !ok || err != nil {
		t.Fatal(ok, err)
	}

	allowed, err := IsAllowed("built-in", "admin", "GET", "/api/get-users", "built-in", "")
	if err != nil || allowed {
		t.Errorf("a forbidden admin is allowed: %v, %v", allowed, err)
	}

	// the browser of a forbidden user must still reach these to switch accounts
	ok, err = object.UpdateUser("built-in/admin", &object.User{Owner: "built-in", Name: "admin", IsForbidden: true}, []string{"is_forbidden"}, true)
	InitApi()
	for _, path := range []string{"/api/login", "/api/logout"} {
		allowed, err = IsAllowed("built-in", "admin", "POST", path, "", "")
		if err != nil || !allowed {
			t.Errorf("%s: %v, %v", path, allowed, err)
		}
	}
}

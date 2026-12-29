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
	"sync"
	"testing"

	"github.com/xorm-io/core"
)

func TestIncrementalUserId(t *testing.T) {
	initTestDb(t)
	application := addTestOrg(t, "org1")
	application.SignupItems = []*SignupItem{{Name: "ID", Rule: "Incremental"}}

	addGroupTestUser(t, &User{Owner: "org1", Name: "old", Id: "41"})
	addGroupTestUser(t, &User{Owner: "org1", Name: "uuid", Id: "not-a-number"})

	next := func() string {
		id, err := GenerateIdForNewUser(application)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := next()
	if first != "42" {
		t.Fatalf("first ID = %s, want 42", first)
	}
	addGroupTestUser(t, &User{Owner: "org1", Name: "new", Id: first})
	if _, err := DeleteUser(&User{Owner: "org1", Name: "new"}); err != nil {
		t.Fatal(err)
	}
	organization, err := getOrganization("admin", "org1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = UpdateOrganization("admin/org1", organization, true, "en"); err != nil {
		t.Fatal(err)
	}
	if id := next(); id != "43" {
		t.Errorf("ID after deleting user 42 = %s, want 43", id)
	}

	// an ID an admin has given out by hand is skipped
	addGroupTestUser(t, &User{Owner: "org1", Name: "manual", Id: "44"})
	if id := next(); id != "45" {
		t.Errorf("ID = %s, want 45", id)
	}

	ids := sync.Map{}
	wg := sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := GenerateIdForNewUser(application)
			if err != nil {
				t.Error(err)
			} else if _, taken := ids.LoadOrStore(id, true); taken {
				t.Errorf("ID %s was given out twice", id)
			}
		}()
	}
	wg.Wait()
}

func TestReplacingAnOrganizationKeepsItsUserIdCounter(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")
	if _, err := ormer.Engine.ID(core.PK{"admin", "org1"}).Cols("user_id_counter").Update(&Organization{UserIdCounter: 7}); err != nil {
		t.Fatal(err)
	}

	// init data in replace mode deletes the organization and adds it again
	initDefinedOrganization(&Organization{Owner: "admin", Name: "org1", PasswordType: "plain"}, nil)

	organization, err := getOrganization("admin", "org1")
	if err != nil || organization == nil || organization.UserIdCounter != 7 {
		t.Errorf("organization = %v, %v, want the counter 7", organization, err)
	}
}

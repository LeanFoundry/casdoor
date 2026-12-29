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
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestInvitationEditKeepsUsedCount(t *testing.T) {
	initTestDb(t)
	invitation := &Invitation{Owner: "org1", Name: "inv", Code: "c", DefaultCode: "c", Quota: 5, State: "Active"}
	if _, err := AddInvitation(invitation, "en"); err != nil {
		t.Fatal(err)
	}
	if _, err := ormer.Engine.ID([]interface{}{"org1", "inv"}).Cols("used_count").Update(&Invitation{UsedCount: 3}); err != nil {
		t.Fatal(err)
	}

	// the edit page loaded the invitation before the sign-ups
	invitation.State = "Suspended"
	if _, err := UpdateInvitation("org1/inv", invitation, "en"); err != nil {
		t.Fatal(err)
	}
	if stored, _ := getInvitation("org1", "inv"); stored.UsedCount != 3 || stored.State != "Suspended" {
		t.Errorf("used count = %d, state = %s", stored.UsedCount, stored.State)
	}
}

func TestInvitationQuotaWithParallelSignups(t *testing.T) {
	initTestDb(t)
	addTestOrg(t, "org1")
	invitation := &Invitation{Owner: "org1", Name: "inv", Code: "c", DefaultCode: "c", Quota: 1, State: "Active"}
	if _, err := AddInvitation(invitation, "en"); err != nil {
		t.Fatal(err)
	}

	added := atomic.Int32{}
	wg := sync.WaitGroup{}
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// every sign-up has read the invitation before the others counted their use
			loaded := *invitation
			if ok, err := AddUserWithInvitation(&User{Owner: "org1", Name: fmt.Sprintf("u%d", i)}, &loaded, "en"); ok && err == nil {
				added.Add(1)
			}
		}(i)
	}
	wg.Wait()

	stored, _ := getInvitation("org1", "inv")
	if added.Load() != 1 || stored.UsedCount != 1 {
		t.Errorf("added = %d, used count = %d, want 1 and 1", added.Load(), stored.UsedCount)
	}

	// a failed sign-up gives its use back
	stored.Quota = 2
	if _, err := UpdateInvitation("org1/inv", stored, "en"); err != nil {
		t.Fatal(err)
	}
	users, err := GetUsers("org1")
	if err != nil || len(users) != 1 {
		t.Fatalf("users = %v, %v", users, err)
	}
	if _, err = AddUserWithInvitation(&User{Owner: "org1", Name: users[0].Name}, stored, "en"); err == nil {
		t.Errorf("the duplicate user was added")
	}
	if stored, _ = getInvitation("org1", "inv"); stored.UsedCount != 1 {
		t.Errorf("used count after a failed sign-up = %d", stored.UsedCount)
	}
}

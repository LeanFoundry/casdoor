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
	"strings"
	"testing"
)

func TestDeleteOrganizationInUse(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "orga")
	addTestApplication(t, &Application{Name: "app-a", Organization: "orga"})
	addFixtureUser(t, "orga", "alice")
	addFixtureUser(t, "orga", "bob")

	affected, err := DeleteOrganization(&Organization{Owner: "admin", Name: "orga"})
	if affected || err == nil || !strings.Contains(err.Error(), "2 user(s) and 1 application(s)") {
		t.Fatalf("affected: %v, error: %v", affected, err)
	}
	assertCount(t, &Organization{Name: "orga"}, 1)

	addTestOrganization(t, "empty")
	affected, err = DeleteOrganization(&Organization{Owner: "admin", Name: "empty"})
	mustSucceed(t, err)
	if !affected {
		t.Error("an empty organization was not deleted")
	}
}

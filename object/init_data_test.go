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

func applyTestInitData(t *testing.T, merge bool, data string) {
	t.Helper()
	oldMerge := initDataMerge
	initDataMerge = merge
	defer func() { initDataMerge = oldMerge }()
	mustSucceed(t, applyInitData(data))
}

func TestMergeInitDataReplacesLists(t *testing.T) {
	initTestDb(t)
	applyTestInitData(t, true, `{"applications": [{"owner": "admin", "name": "app", "organization": "built-in",
		"providers": [{"name": "p_a", "canSignUp": true, "canUnlink": true}, {"name": "p_b"}]}],
		"providers": [{"owner": "admin", "name": "p_a", "userMapping": {"id": "sub", "email": "mail"}}]}`)
	applyTestInitData(t, true, `{"applications": [{"owner": "admin", "name": "app", "providers": [{"name": "p_b"}]}],
		"providers": [{"owner": "admin", "name": "p_a", "userMapping": {"id": "sub"}}]}`)

	application := &Application{Owner: "admin", Name: "app"}
	_, err := ormer.Engine.Get(application)
	mustSucceed(t, err)
	if len(application.Providers) != 1 || application.Providers[0].Name != "p_b" || application.Providers[0].CanSignUp || application.Providers[0].CanUnlink {
		t.Errorf("the providers: %+v", application.Providers[0])
	}
	provider, err := GetProvider("admin/p_a")
	mustSucceed(t, err)
	if len(provider.UserMapping) != 1 {
		t.Errorf("the removed map key is still there: %v", provider.UserMapping)
	}
}

func TestInitDataKeepsUserIds(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "orga")
	addTestApplication(t, &Application{Name: "app-a", Organization: "orga"})
	assertId := func(name string, want string) {
		t.Helper()
		user, err := getUser("orga", name)
		mustSucceed(t, err)
		if user.Id != want {
			t.Errorf("the ID of %s is %q, want %q", name, user.Id, want)
		}
	}
	data := `{"users": [{"owner": "orga", "name": "with-id", "id": "id-from-file", "password": "x"}, {"owner": "orga", "name": "without-id", "password": "x"}]}`

	applyTestInitData(t, false, data)
	assertId("with-id", "id-from-file")
	user, err := getUser("orga", "without-id")
	mustSucceed(t, err)
	if user.Id == "" {
		t.Fatal("no ID was created")
	}

	applyTestInitData(t, false, data)
	assertId("with-id", "id-from-file")
	assertId("without-id", user.Id)
}

func TestInitDataApplicationWithoutOrganization(t *testing.T) {
	initTestDb(t)
	data := `{"applications": [{"owner": "admin", "name": "app"}]}`

	applyTestInitData(t, false, data)
	applyTestInitData(t, false, data)
}

func TestMergeInitDataUpdatesOrganizationProvider(t *testing.T) {
	initTestDb(t)
	applyTestInitData(t, true, `{"providers": [{"owner": "orgi", "name": "p_org", "clientId": "one"}]}`)
	applyTestInitData(t, true, `{"providers": [{"owner": "orgi", "name": "p_org", "clientId": "two"}]}`)

	provider, err := GetProvider("orgi/p_org")
	mustSucceed(t, err)
	if provider.ClientId != "two" {
		t.Errorf("the client ID is still %q", provider.ClientId)
	}
}

func TestInitDataAfterUserRename(t *testing.T) {
	for _, merge := range []bool{false, true} {
		initTestDb(t)
		addTestOrganization(t, "orga")
		addTestApplication(t, &Application{Name: "app-a", Organization: "orga"})
		data := `{"users": [{"owner": "orga", "name": "alice", "id": "id-1", "password": "x"}],
			"third_party_links": [{"owner": "orga", "userName": "alice", "providerName": "p", "providerId": "1"}]}`
		applyTestInitData(t, merge, data)
		user, err := getUser("orga", "alice")
		mustSucceed(t, err)
		user.Name = "alicia"
		_, err = UpdateUser("orga/alice", user, []string{"name"}, true)
		mustSucceed(t, err)

		applyTestInitData(t, merge, data)

		assertCount(t, &User{Id: "id-1"}, 1)
		assertCount(t, &ThirdPartyLink{Owner: "orga", ProviderId: "1"}, 1)
	}
}

func TestInitDataKeepsTheIdInTheDatabase(t *testing.T) {
	for _, merge := range []bool{false, true} {
		initTestDb(t)
		addTestOrganization(t, "orga")
		addTestApplication(t, &Application{Name: "app-a", Organization: "orga"})
		applyTestInitData(t, merge, `{"users": [{"owner": "orga", "name": "alice", "id": "id-1", "password": "x"}]}`)

		applyTestInitData(t, merge, `{"users": [{"owner": "orga", "name": "alice", "id": "id-2", "password": "x"}]}`)

		assertCount(t, &User{Owner: "orga", Name: "alice", Id: "id-1"}, 1)
	}
}

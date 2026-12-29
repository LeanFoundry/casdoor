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

func addTestApplication(t *testing.T, application *Application) {
	t.Helper()
	_, err := AddApplication(application, "en")
	mustSucceed(t, err)
}

func TestRefusedApplicationRenameChangesNothing(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "orga")
	addTestApplication(t, &Application{Name: "app-a", Organization: "orga", ClientId: "client-a"})
	addTestApplication(t, &Application{Name: "app-b", Organization: "orga", ClientId: "client-b"})
	_, err := ormer.Engine.Insert(&User{Owner: "orga", Name: "alice", SignupApplication: "app-a"})
	mustSucceed(t, err)

	for _, change := range []func(*Application){
		func(application *Application) { application.ClientId = "client-b" },
		func(application *Application) { application.IsShared = true },
		func(application *Application) { application.Name = "app-b" },
	} {
		application, err := getApplication("admin", "app-a")
		mustSucceed(t, err)
		application.Name = "app-new"
		change(application)

		if _, err = UpdateApplication("admin/app-a", application, true, "en", nil); err == nil {
			t.Errorf("the update to %s, client %s, shared %v succeeded", application.Name, application.ClientId, application.IsShared)
		}
		assertCount(t, &User{Owner: "orga", SignupApplication: "app-a"}, 1)
	}
}

func TestRenameApplicationKeepsTokensAndPermissions(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "orga")
	addTestApplication(t, &Application{Name: "app-a", Organization: "orga"})
	addFixtureUser(t, "orga", "alice")
	addTestPermission(t, "orga", "orga/alice", "app-a")
	_, err := ormer.Engine.Insert(
		&Token{Owner: "admin", Name: "token", Application: "app-a", Organization: "orga"},
		&Session{Owner: "orga", Name: "alice", Application: "app-a"},
		&SamlSession{Owner: "orga", Name: "alice", SessionIndex: "1", Application: "admin/app-a"},
		&Invitation{Owner: "orga", Name: "invitation", Application: "app-a"},
		&Key{Owner: "orga", Name: "key", Application: "app-a"},
		&MagicLink{Owner: "orga", Name: "link", Application: "app-a"},
	)
	mustSucceed(t, err)

	application, err := getApplication("admin", "app-a")
	mustSucceed(t, err)
	application.Name = "app-z"
	application.DisplayName = "Z"
	affected, err := UpdateApplication("admin/app-a", application, true, "en", nil)
	mustSucceed(t, err)
	if !affected {
		t.Fatal("the application was not updated")
	}

	renamed, err := getApplication("admin", "app-z")
	mustSucceed(t, err)
	if renamed == nil || renamed.DisplayName != "Z" {
		t.Fatalf("the renamed application: %+v", renamed)
	}
	for _, bean := range []interface{}{
		&Token{Application: "app-z"}, &Session{Application: "app-z"}, &SamlSession{Application: "admin/app-z"},
		&Invitation{Application: "app-z"}, &Key{Application: "app-z"}, &MagicLink{Application: "app-z"},
	} {
		assertCount(t, bean, 1)
	}
	assertEnforce(t, "orga/perm", "orga/alice", "app-z")
}

func TestRenameApplicationToADeletedName(t *testing.T) {
	initTestDb(t)
	addTestOrganization(t, "orga")
	addTestApplication(t, &Application{Name: "portal-new", Organization: "orga"})
	// the sessions of a deleted application stay
	_, err := ormer.Engine.Insert(
		&Session{Owner: "orga", Name: "alice", Application: "portal", SessionId: []string{"old"}},
		&Session{Owner: "orga", Name: "alice", Application: "portal-new", SessionId: []string{"new"}},
	)
	mustSucceed(t, err)

	application, err := getApplication("admin", "portal-new")
	mustSucceed(t, err)
	application.Name = "portal"
	_, err = UpdateApplication("admin/portal-new", application, true, "en", nil)
	mustSucceed(t, err)

	session := &Session{Owner: "orga", Name: "alice", Application: "portal"}
	_, err = ormer.Engine.Get(session)
	mustSucceed(t, err)
	if len(session.SessionId) != 1 || session.SessionId[0] != "new" {
		t.Errorf("the session: %v", session.SessionId)
	}
}

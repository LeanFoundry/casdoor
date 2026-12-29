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

package routers

import (
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	"github.com/casdoor/casdoor/authz"
	"github.com/casdoor/casdoor/object"
)

func initTestDb(t *testing.T) {
	t.Helper()

	t.Setenv("driverName", "sqlite")
	t.Setenv("dataSourceName", "file:"+filepath.Join(t.TempDir(), "casdoor.db")+"?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	object.InitConfig()
	object.InitDb()
	object.InitUserManager()
	authz.InitApi()
	initTestSessions(t)
}

func newSignedInContext(t *testing.T, userId string, url string) *context.Context {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, url, nil)
	ctx := context.NewContext()
	ctx.Reset(httptest.NewRecorder(), request)
	store, err := web.GlobalSessions.SessionStart(ctx.ResponseWriter, request)
	if err != nil {
		t.Fatal(err)
	}
	ctx.Input.CruSession = store
	if err = store.Set(stdcontext.Background(), "username", userId); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func TestApiFilterSignsOutForbiddenUser(t *testing.T) {
	initTestDb(t)

	if _, err := object.AddOrganization(&object.Organization{Owner: "admin", Name: "org"}); err != nil {
		t.Fatal(err)
	}
	if _, err := object.AddApplication(&object.Application{Name: "app-org", Organization: "org"}, "en"); err != nil {
		t.Fatal(err)
	}
	user := &object.User{Owner: "org", Name: "boss", IsAdmin: true}
	if _, err := object.AddUser(user, "en"); err != nil {
		t.Fatal(err)
	}

	ctx := newSignedInContext(t, "org/boss", "/api/get-users?owner=org")
	ApiFilter(ctx)
	if ctx.ResponseWriter.Started || getSessionUser(ctx) != "org/boss" {
		t.Fatal("an active organization admin was refused")
	}

	user.IsForbidden = true
	if _, err := object.UpdateUser("org/boss", user, []string{"is_forbidden"}, true); err != nil {
		t.Fatal(err)
	}

	ctx = newSignedInContext(t, "org/boss", "/api/get-users?owner=org")
	ApiFilter(ctx)
	if !ctx.ResponseWriter.Started {
		t.Error("a forbidden user's session still has admin rights")
	}
	if getSessionUser(ctx) != "" {
		t.Error("the forbidden user's session was not signed out")
	}

	ctx = newSignedInContext(t, "org/boss", "/api/get-account")
	ApiFilter(ctx)
	if ctx.Input.GetData("currentUserId") != "" || ctx.ResponseWriter.Started {
		t.Error("the forbidden user is not treated as anonymous")
	}
}

func TestEnforceByResourceIsAuthorizedForTheCallersOrganization(t *testing.T) {
	initTestDb(t)
	_, err := object.AddApplication(&object.Application{Owner: "admin", Name: "app-org1", Organization: "org1", ClientId: "id-org1"}, "en")
	if err != nil {
		t.Fatal(err)
	}

	for url, want := range map[string]string{
		"/api/enforce?resourceId=shared":           "org1",
		"/api/enforce?resourceId=shared&id=org2/x": "org1",
		"/api/enforce?permissionId=org2/x":         "org2",
		"/api/batch-enforce?permissionId=org2/x":   "org2",
	} {
		ctx := context.NewContext()
		ctx.Reset(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, url, nil))
		ctx.Input.SetData("currentUserId", "app/app-org1")

		objects, err := getObjects(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if objects[0].Owner != want {
			t.Errorf("%s is authorized for %q, want %q", url, objects[0].Owner, want)
		}
	}
}

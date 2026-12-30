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
	"testing"

	"github.com/LeanFoundry/door/object"
	"github.com/beego/beego/v2/server/web/context"
	"github.com/beego/beego/v2/server/web/session"
)

func TestLinksDoNotSignTheBrowserIn(t *testing.T) {
	initTestDb(t)
	application, err := object.GetApplication("admin/app-built-in")
	if err != nil {
		t.Fatal(err)
	}
	_, err = object.AddToken(&object.Token{Owner: "admin", Name: "token", Application: application.Name, Organization: "built-in", User: "admin", AccessToken: "access", CreatedTime: "2999-01-01T00:00:00Z", ExpiresIn: 3600})
	if err != nil {
		t.Fatal(err)
	}
	user, err := object.GetUser("built-in/admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = object.SetUserField(user, "password", "secret"); err != nil {
		t.Fatal(err)
	}

	provider, err := session.GetProvider("file")
	if err != nil {
		t.Fatal(err)
	}
	lazy := &lazySessionProvider{Provider: provider, anonymousLimit: 3}
	if err = lazy.SessionInit(stdcontext.Background(), 3600, t.TempDir()); err != nil {
		t.Fatal(err)
	}

	for query, want := range map[string]string{
		"access_token=access":                     "built-in/admin",
		"accessToken=access":                      "built-in/admin",
		"username=built-in/admin&password=secret": "",
	} {
		sid := "0123456789abcdef0123456789abcdef"
		store, err := lazy.SessionRead(stdcontext.Background(), sid)
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.NewContext()
		ctx.Reset(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/get-account?"+query, nil))
		ctx.Input.CruSession = store

		AutoSigninFilter(ctx)
		if got := getSessionUser(ctx); got != want {
			t.Errorf("%s: the request runs as %q, want %q", query, got, want)
		}
		if exists, _ := lazy.SessionExist(stdcontext.Background(), sid); exists {
			t.Errorf("%s: the browser stays signed in", query)
		}
	}
}

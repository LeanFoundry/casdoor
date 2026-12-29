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

package controllers

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	"github.com/beego/beego/v2/server/web/session"
	"github.com/casdoor/casdoor/object"
)

// initTestDb gives the test an empty, initialized SQLite database and an in-memory session store.
func initTestDb(t *testing.T) {
	t.Helper()

	t.Setenv("driverName", "sqlite")
	t.Setenv("dataSourceName", "file:"+filepath.Join(t.TempDir(), "casdoor.db")+"?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	object.InitConfig()
	object.InitDb()
	object.InitUserManager()

	manager, err := session.NewManager("memory", session.NewManagerConfig(session.CfgCookieName("casdoor_session_id"), session.CfgSetCookie(true), session.CfgGcLifeTime(3600), session.CfgMaxLifeTime(3600)))
	if err != nil {
		t.Fatal(err)
	}
	web.GlobalSessions = manager
}

// callApi runs one ApiController method as userId ("" = signed out). It skips the filters, so authz isn't applied.
func callApi(t *testing.T, method string, userId string, httpMethod string, url string, body string) *httptest.ResponseRecorder {
	t.Helper()

	handler := web.NewControllerRegister()
	handler.Add("/*", &ApiController{}, web.WithRouterMethods(&ApiController{}, "*:"+method))
	err := handler.InsertFilter("/*", web.BeforeExec, func(ctx *context.Context) {
		if userId != "" {
			_ = ctx.Input.CruSession.Set(ctx.Request.Context(), "username", userId)
		}
	})
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(httpMethod, url, strings.NewReader(body))
	if httpMethod == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestCallApi(t *testing.T) {
	initTestDb(t)

	response := callApi(t, "GetAccount", "built-in/admin", http.MethodGet, "/api/get-account", "").Body.String()
	if !strings.Contains(response, `"name": "admin"`) {
		t.Errorf("the signed-in account is missing: %.300s", response)
	}

	response = callApi(t, "GetAccount", "", http.MethodGet, "/api/get-account", "").Body.String()
	if !strings.Contains(response, `"status": "error"`) {
		t.Errorf("a signed-out request got an account: %.300s", response)
	}
}

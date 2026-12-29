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

package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/session"
	"github.com/casdoor/casdoor/authz"
	"github.com/casdoor/casdoor/object"
)

func TestRefusedTokenAnswerHasCorsHeaders(t *testing.T) {
	t.Setenv("driverName", "sqlite")
	t.Setenv("dataSourceName", "file:"+filepath.Join(t.TempDir(), "casdoor.db")+"?cache=shared&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	t.Chdir("conf") // the configuration is read from ../conf
	object.InitConfig()
	object.InitDb()
	object.InitUserManager()
	authz.InitApi()

	manager, err := session.NewManager("memory", session.NewManagerConfig(session.CfgCookieName("casdoor_session_id"), session.CfgSetCookie(true), session.CfgGcLifeTime(3600), session.CfgMaxLifeTime(3600)))
	if err != nil {
		t.Fatal(err)
	}
	web.GlobalSessions = manager
	web.BConfig.WebConfig.Session.SessionOn = true
	insertFilters()

	request := httptest.NewRequest(http.MethodGet, "/api/userinfo", nil)
	request.Header.Set("Origin", "https://app.example.com")
	request.Header.Set("Authorization", "Bearer expired-or-unknown")
	response := httptest.NewRecorder()
	web.BeeApp.Handlers.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", response.Code)
	}
	if origin := response.Header().Get("Access-Control-Allow-Origin"); origin != "https://app.example.com" {
		t.Errorf("Access-Control-Allow-Origin = %q", origin)
	}
}

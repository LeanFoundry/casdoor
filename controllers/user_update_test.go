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
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/casdoor/casdoor/object"
	"github.com/casdoor/casdoor/util"
)

// initUserTest is initTestDb with an organization, an application and the user org1/me in the group staff, on the
// server of casdoorTestPostgres when that is set.
func initUserTest(t *testing.T) {
	t.Helper()

	initTestDb(t)
	if server := os.Getenv("casdoorTestPostgres"); server != "" {
		dbName := "test_" + util.GetRandomName() + util.GetRandomName()
		t.Setenv("driverName", "postgres")
		t.Setenv("dbName", dbName)
		t.Setenv("dataSourceName", fmt.Sprintf("%s dbname=%s", server, dbName))
		object.InitConfig()
		object.InitDb()
		object.InitUserManager()
	}

	_, err := object.AddOrganization(&object.Organization{Owner: "admin", Name: "org1", PasswordType: "plain", AccountItems: object.GetDefaultAccountItems()})
	if err == nil {
		_, err = object.AddApplication(&object.Application{Name: "app1", Organization: "org1"}, "en")
	}
	for _, name := range []string{"staff", "admins"} {
		if err == nil {
			_, err = object.AddGroup(&object.Group{Owner: "org1", Name: name, ParentId: "org1", IsTopGroup: true})
		}
	}
	if err == nil {
		_, err = object.AddUser(&object.User{Owner: "org1", Name: "me", DisplayName: "Me", Groups: []string{"org1/staff"}}, "en")
	}
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdateUserColumnsKeepsAdminOnlyFields(t *testing.T) {
	initUserTest(t)

	for columns, body := range map[string]string{
		"groups":     `{"owner":"org1","name":"me","groups":["org1/admins"]}`,
		"properties": `{"owner":"org1","name":"me","properties":{"department":"finance"}}`,
		"mfa_items":  `{"owner":"org1","name":"me","mfaItems":[{"name":"app","rule":"Optional"}]}`,
	} {
		response := callApi(t, "UpdateUser", "org1/me", http.MethodPost, "/api/update-user?id=org1/me&columns="+columns, body).Body.String()
		// only Groups is answered with an error, the others are put back without one
		if columns == "groups" && !strings.Contains(response, `"status": "error"`) {
			t.Errorf("%s: the change was accepted: %.300s", columns, response)
		}
	}
	response := callApi(t, "UpdateUser", "org1/me", http.MethodPost, "/api/update-user?id=org1/me&columns=groups", `{"owner":"org1","name":"me","groups":["built-in/other"]}`).Body.String()
	if !strings.Contains(response, `"status": "error"`) {
		t.Errorf("a group of another organization was accepted: %.300s", response)
	}

	user, err := object.GetUser("org1/me")
	if err != nil {
		t.Fatal(err)
	}
	if len(user.Groups) != 1 || user.Groups[0] != "org1/staff" || len(user.Properties) != 0 || len(user.MfaItems) != 0 {
		t.Errorf("groups = %v, properties = %v, mfa items = %v", user.Groups, user.Properties, user.MfaItems)
	}
}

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
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func addOrgWithApp(t *testing.T, org string) {
	t.Helper()
	_, err := object.AddOrganization(&object.Organization{Owner: "admin", Name: org})
	if err != nil {
		t.Fatal(err)
	}
	_, err = object.AddApplication(&object.Application{Owner: "admin", Name: "app-" + org, Organization: org, ClientId: "id-" + org}, "en")
	if err != nil {
		t.Fatal(err)
	}
}

func TestApplicationCredentialsReadRecords(t *testing.T) {
	initTestDb(t)
	addOrgWithApp(t, "org1")
	for _, org := range []string{"org1", "org2"} {
		if !object.AddRecord(&object.Record{Owner: org, Organization: org, Name: "record-" + org, Action: "act-" + org}) {
			t.Fatal("the record was not added")
		}
	}
	_, err := object.AddUser(&object.User{Owner: "org1", Name: "alice", Id: "alice"}, "en")
	if err != nil {
		t.Fatal(err)
	}

	get := func(userId string) string {
		return callApi(t, "GetRecords", userId, http.MethodGet, "/api/get-records?pageSize=10&p=1", "").Body.String()
	}

	body := get("app/app-built-in")
	if !strings.Contains(body, "act-org1") || !strings.Contains(body, "act-org2") {
		t.Errorf("a built-in application doesn't read all records: %.300s", body)
	}
	body = get("app/app-org1")
	if !strings.Contains(body, "act-org1") || strings.Contains(body, "act-org2") {
		t.Errorf("an organization's application must read its own records only: %.300s", body)
	}
	for _, userId := range []string{"org1/alice", "app-dcr/app-org1", "app/unknown", ""} {
		if body = get(userId); !strings.Contains(body, `"status": "error"`) {
			t.Errorf("%q read records: %.300s", userId, body)
		}
	}
}

func TestEnforceByResourceStaysInTheCallersOrganization(t *testing.T) {
	initTestDb(t)
	addOrgWithApp(t, "org1")
	for _, org := range []string{"org1", "org2"} {
		_, err := object.AddPermission(&object.Permission{
			Owner: org, Name: "p-" + org, Users: []string{org + "/alice"}, Resources: []string{"shared"}, Actions: []string{"Read"},
			Model: org + "/m-" + org, ResourceType: "Custom", Effect: "Allow", IsEnabled: true, State: "Approved",
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	enforce := func(userId string) string {
		return callApi(t, "Enforce", userId, http.MethodPost, "/api/enforce?resourceId=shared", `["org2/alice","shared","Read"]`).Body.String()
	}

	body := enforce("app/app-org1")
	if strings.Contains(body, "org2/m-org2") || !strings.Contains(body, "org1/m-org1") {
		t.Errorf("org1 must get the decisions of its own permissions only: %.300s", body)
	}
	body = enforce("app/app-built-in")
	if !strings.Contains(body, "org2/m-org2") || !strings.Contains(body, "org1/m-org1") {
		t.Errorf("a global admin must get all decisions: %.300s", body)
	}
}

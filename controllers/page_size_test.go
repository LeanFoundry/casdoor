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
	"strings"
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestListsAlwaysHaveAPageSize(t *testing.T) {
	initTestDb(t)

	for i := 0; i < 101; i++ {
		object.AddRecord(&object.Record{Name: fmt.Sprintf("r%d", i), Organization: "built-in", Method: "POST", Action: "test"})
	}

	response := callApi(t, "GetRecords", "built-in/admin", http.MethodGet, "/api/get-records", "").Body.String()
	if count := strings.Count(response, `"action": "test"`); count != 100 {
		t.Errorf("records without pageSize = %d, want 100", count)
	}

	for limit, want := range map[string]int{"": 100, "0": 100, "-1": 100, "abc": 100, "20": 20, "1000000": 1000} {
		if got := getPageSize(limit, 100); got != want {
			t.Errorf("getPageSize(%q) = %d, want %d", limit, got, want)
		}
	}
}

// web-old and other clients read these two lists without a page size and expect all of a normal account
func TestSessionAndResourceListsDefaultToTheLargestPage(t *testing.T) {
	initTestDb(t)

	for i := 0; i < 101; i++ {
		name := fmt.Sprintf("n%d", i)
		if _, err := object.AddSession(&object.Session{Owner: "built-in", Name: name, Application: "app-built-in", SessionId: []string{name}}); err != nil {
			t.Fatal(err)
		}
		if _, err := object.AddResource(&object.Resource{Owner: "built-in", Name: name, User: "admin"}); err != nil {
			t.Fatal(err)
		}
	}

	response := callApi(t, "GetSessions", "built-in/admin", http.MethodGet, "/api/get-sessions?owner=built-in", "").Body.String()
	if count := strings.Count(response, `"application": "app-built-in"`); count != 101 {
		t.Errorf("sessions without pageSize = %d, want 101", count)
	}
	response = callApi(t, "GetResources", "built-in/admin", http.MethodGet, "/api/get-resources?owner=built-in", "").Body.String()
	if count := strings.Count(response, `"user": "admin"`); count != 101 {
		t.Errorf("resources without pageSize = %d, want 101", count)
	}
}

func TestRecordFilterReturnsTheNewestRecordsOnly(t *testing.T) {
	initTestDb(t)

	for i := 0; i < 1001; i++ {
		object.AddRecord(&object.Record{Name: fmt.Sprintf("r%d", i), Organization: "built-in", Method: "POST", Action: fmt.Sprintf("a%d", i)})
	}

	response := callApi(t, "GetRecordsByFilter", "built-in/admin", http.MethodPost, "/api/get-records-filter", "{}").Body.String()
	if count := strings.Count(response, `"action": "a`); count != 1000 {
		t.Errorf("filtered records = %d, want 1000", count)
	}
	newest, older := strings.Index(response, `"action": "a1000"`), strings.Index(response, `"action": "a999"`)
	if newest < 0 || newest > older || strings.Contains(response, `"action": "a0"`) {
		t.Errorf("filtered records are not the newest ones, newest first: %.300s", response)
	}
}

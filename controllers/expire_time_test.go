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

func TestExpireTimeMustBeRfc3339(t *testing.T) {
	initTestDb(t)

	body := `{"owner":"built-in","name":"p1","users":["built-in/admin"],"resources":["app-built-in"],"actions":["Read"],"effect":"Allow","resourceType":"Application","expireTime":"%s"}`
	response := callApi(t, "AddPermission", "built-in/admin", http.MethodPost, "/api/add-permission", fmt.Sprintf(body, "2027-01-31")).Body.String()
	if !strings.Contains(response, "RFC 3339") {
		t.Errorf("add-permission accepted a bad expire time: %s", response)
	}

	callApi(t, "AddPermission", "built-in/admin", http.MethodPost, "/api/add-permission", fmt.Sprintf(body, "2027-01-31T00:00:00Z"))
	for _, api := range []string{"UpdatePermission", "UpdatePermissions"} {
		request := fmt.Sprintf(body, "2027-01-31")
		if api == "UpdatePermissions" {
			request = "[" + request + "]"
		}
		response = callApi(t, api, "built-in/admin", http.MethodPost, "/api/update?id=built-in/p1", request).Body.String()
		if !strings.Contains(response, "RFC 3339") {
			t.Errorf("%s accepted a bad expire time: %s", api, response)
		}
	}

	key := `{"owner":"built-in","name":"k1","organization":"built-in","expireTime":"tomorrow"}`
	if _, err := object.AddKey(&object.Key{Owner: "built-in", Name: "k2", Organization: "built-in"}); err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"AddKey", "UpdateKey"} {
		response = callApi(t, api, "built-in/admin", http.MethodPost, "/api/key?id=built-in/k2", key).Body.String()
		if !strings.Contains(response, "RFC 3339") {
			t.Errorf("%s accepted a bad expire time: %s", api, response)
		}
	}
}

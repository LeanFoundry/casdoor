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
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/LeanFoundry/door/object"
	"github.com/LeanFoundry/door/util"
)

func TestDeviceAuthIsBounded(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")
	application, err := object.GetApplication("admin/app-lab-a")
	if err != nil {
		t.Fatal(err)
	}
	application.SigninMethods = []*object.SigninMethod{{Name: "Device login"}}
	application.Scopes = []*object.ScopeItem{{Name: "profile"}}
	ok, err := object.UpdateApplication("admin/app-lab-a", application, true, "en", nil)
	must(t, ok, err)

	request := func(query url.Values) string {
		query.Set("client_id", application.ClientId)
		response, _ := signinRequest(t, "DeviceAuth", nil, "", "/api/device-auth?"+query.Encode(), "")
		return response
	}
	for _, query := range []url.Values{
		{"scope": {strings.Repeat("profile ", 100)}},
		{"scope": {"unknown"}},
		{"resource": {"https://api.example/" + strings.Repeat("a", 300)}},
	} {
		if response := request(query); strings.Contains(response, "device_code") {
			t.Errorf("accepted %.60v: %.300s", query, response)
		}
	}
	if response := request(url.Values{"scope": {"profile"}}); !strings.Contains(response, "device_code") {
		t.Fatalf("a normal request was refused: %.300s", response)
	}

	for i := 0; i < 99; i++ {
		request(url.Values{})
	}
	if response := request(url.Values{}); strings.Contains(response, "device_code") {
		t.Errorf("one client opened more than 100 requests: %.300s", response)
	}
	otherClient := httptest.NewRequest("POST", "/", nil)
	otherClient.RemoteAddr = "203.0.113.9:1234"
	if object.HasTooManyDeviceAuths(util.GetClientNetwork(otherClient)) {
		t.Error("the requests of one client block another")
	}
	object.DeviceAuthMap.Range(func(key, value any) bool {
		object.DeviceAuthMap.Delete(key)
		return true
	})

	for i := 0; i < 20000; i++ {
		object.DeviceAuthMap.Store(fmt.Sprintf("fill-%d", i), object.DeviceAuthCache{RequestAt: time.Now()})
	}
	defer object.DeviceAuthMap.Range(func(key, value any) bool {
		object.DeviceAuthMap.Delete(key)
		return true
	})
	if response := request(url.Values{}); strings.Contains(response, "device_code") {
		t.Errorf("accepted with 10000 requests open: %.300s", response)
	}
}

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
	"testing"
	"time"

	"github.com/LeanFoundry/door/object"
)

func TestRefusedDeviceApprovalKeepsTheUserCode(t *testing.T) {
	initTestDb(t)
	addTestApp(t, "lab-a")
	addTestApp(t, "lab-b")
	user := addTestUser(t, &object.User{Owner: "lab-b", Name: "bob"})

	cache := object.DeviceAuthCache{ApplicationId: "admin/app-lab-a", RequestAt: time.Now()}
	object.DeviceAuthMap.Store("device-keep", cache)
	cache.UserName = "device-keep"
	object.DeviceAuthMap.Store("user-keep", cache)

	response, _ := signinRequest(t, "Login", map[string]string{"username": user.GetId()}, "", "/api/login", `{"type": "device", "application": "app-lab-b", "userCode": "user-keep"}`)
	if _, ok := object.DeviceAuthMap.Load("user-keep"); !ok {
		t.Errorf("the user code is gone after a refusal: %.300s", response)
	}
}

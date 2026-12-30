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
	"testing"

	"github.com/LeanFoundry/door/object"
)

func TestPermissionApprovalRecordsApprover(t *testing.T) {
	initTestDb(t)

	body := `{"owner":"built-in","name":"p1","users":["built-in/admin"],"resources":["app-built-in"],"actions":["Read"],"effect":"Allow","resourceType":"Application","state":"%s","approver":"%s"}`
	check := func(api string, state string, sent string, approver string) {
		t.Helper()
		response := callApi(t, api, "built-in/admin", http.MethodPost, "/api/permission?id=built-in/p1", fmt.Sprintf(body, state, sent)).Body.String()
		permission, err := object.GetPermission("built-in/p1")
		if err != nil || permission == nil {
			t.Fatalf("%s: %v, %s", api, err, response)
		}
		if permission.Approver != approver || (permission.ApproveTime == "") != (approver == "") {
			t.Errorf("%s with state %s: approver %q, approveTime %q, want approver %q", api, state, permission.Approver, permission.ApproveTime, approver)
		}
	}

	check("AddPermission", "Pending", "someone", "")
	check("UpdatePermission", "Approved", "", "admin")
	check("UpdatePermission", "Approved", "someone", "admin")
	check("UpdatePermission", "Pending", "admin", "")
}

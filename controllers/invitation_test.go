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

func TestSendInvitationForAllApplications(t *testing.T) {
	initUserTest(t)
	_, err := object.AddInvitation(&object.Invitation{Owner: "org1", Name: "inv", Code: "c", DefaultCode: "c", Application: "All"}, "en")
	if err != nil {
		t.Fatal(err)
	}

	// the application is found, the next check asks for its email provider
	response := callApi(t, "SendInvitation", "built-in/admin", http.MethodPost, "/api/send-invitation?id=org1/inv", `["a@example.com"]`).Body.String()
	if !strings.Contains(response, "Email provider") {
		t.Errorf("send-invitation: %.300s", response)
	}
}

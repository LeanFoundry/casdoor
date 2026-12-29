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

package object

import (
	"testing"

	"github.com/xorm-io/core"
)

func TestUpdateApplicationRefusesUsedClientId(t *testing.T) {
	initTestDb(t)

	if _, err := AddApplication(&Application{Name: "portal", Organization: "built-in"}, "en"); err != nil {
		t.Fatal(err)
	}
	builtIn, err := GetApplication("admin/app-built-in")
	if err != nil {
		t.Fatal(err)
	}
	portal, err := GetApplication("admin/portal")
	if err != nil {
		t.Fatal(err)
	}

	if _, err = ormer.Engine.ID(core.PK{"built-in", "admin"}).Cols("signup_application").Update(&User{SignupApplication: "portal"}); err != nil {
		t.Fatal(err)
	}

	portal.Name = "portal2"
	portal.ClientId = builtIn.ClientId
	if _, err = UpdateApplication("admin/portal", portal, true, "en", nil); err == nil {
		t.Error("a client ID in use was accepted without an error")
	}

	user, err := getUser("built-in", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if user.SignupApplication != "portal" {
		t.Errorf("the refused rename rewrote the signup application to %q", user.SignupApplication)
	}
}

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

package routers

import (
	stdcontext "context"
	"strings"
	"testing"
	"time"

	"github.com/LeanFoundry/door/object"
	"github.com/beego/beego/v2/server/web/context"
)

func TestInactivityTimeout(t *testing.T) {
	initTestDb(t)
	previous := inactiveTimeoutMinutes
	t.Cleanup(func() { inactiveTimeoutMinutes = previous })

	tracked := func(ctx *context.Context) bool {
		_, ok := requestTimeMap.Load(ctx.Input.CruSession.SessionID(stdcontext.Background()))
		return ok
	}

	inactiveTimeoutMinutes = 0
	ctx := newSignedInContext(t, "built-in/admin", "/api/get-account")
	TimeoutFilter(ctx)
	if tracked(ctx) {
		t.Error("a request is remembered although there is no timeout")
	}

	inactiveTimeoutMinutes = 15
	ctx = newSignedInContext(t, "built-in/admin", "/api/userinfo")
	ctx.Input.SetData(requestCredentialUserKey, "built-in/admin")
	TimeoutFilter(ctx)
	if tracked(ctx) {
		t.Error("a request that brings its own credential is remembered")
	}

	application, err := object.GetApplication("admin/app-built-in")
	if err != nil {
		t.Fatal(err)
	}
	application.EnableAutoSignin = true
	application.RedirectUris = []string{"https://app.example.com/callback"}
	if _, err = object.UpdateApplication("admin/app-built-in", application, true, "en", nil); err != nil {
		t.Fatal(err)
	}
	authorize := "/login/oauth/authorize?response_type=code&redirect_uri=https%3A%2F%2Fapp.example.com%2Fcallback&client_id=" + application.ClientId

	for _, test := range []struct {
		name     string
		lastSeen time.Duration // 0: no API request seen
		signedIn time.Duration
		issued   bool
	}{
		{"active", time.Minute, 3 * time.Hour, true},
		{"idle", 2 * time.Hour, 3 * time.Hour, false},
		{"just signed in", 0, time.Minute, true},
		{"idle since sign-in", 0, 2 * time.Hour, false},
	} {
		ctx = newSignedInContext(t, "built-in/admin", authorize)
		if err = ctx.Input.CruSession.Set(stdcontext.Background(), "authTime", time.Now().Add(-test.signedIn).Unix()); err != nil {
			t.Fatal(err)
		}
		if test.lastSeen != 0 {
			requestTimeMap.Store(ctx.Input.CruSession.SessionID(stdcontext.Background()), time.Now().Add(-test.lastSeen))
		}

		redirectUrl, err := fastAutoSignin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(redirectUrl, "code=") != test.issued {
			t.Errorf("%s: redirect = %q", test.name, redirectUrl)
		}
	}
}

func TestInactivityTimeoutOfSessionWithoutRememberedRequest(t *testing.T) {
	initTestDb(t)
	previous := inactiveTimeoutMinutes
	t.Cleanup(func() { inactiveTimeoutMinutes = previous })
	inactiveTimeoutMinutes = 15

	for _, test := range []struct {
		name     string
		lastSeen time.Duration // 0: no API request seen
		signedIn time.Duration // 0: the session has no authTime
		kept     bool
	}{
		{"idle since sign-in", 0, 2 * time.Hour, false},
		{"just signed in", 0, time.Minute, true},
		{"no sign-in time", 0, 0, true},
		{"active", time.Minute, 2 * time.Hour, true},
	} {
		ctx := newSignedInContext(t, "built-in/admin", "/api/get-account")
		if test.signedIn != 0 {
			if err := ctx.Input.CruSession.Set(stdcontext.Background(), "authTime", time.Now().Add(-test.signedIn).Unix()); err != nil {
				t.Fatal(err)
			}
		}
		if test.lastSeen != 0 {
			requestTimeMap.Store(ctx.Input.CruSession.SessionID(stdcontext.Background()), time.Now().Add(-test.lastSeen))
		}

		TimeoutFilter(ctx)

		username, _ := ctx.Input.Session("username").(string)
		if (username != "") != test.kept {
			t.Errorf("%s: username = %q", test.name, username)
		}
		// the next sign-in in this session must not be measured from the old time
		if !test.kept && ctx.Input.Session("authTime") != nil {
			t.Errorf("%s: the signed-out session keeps its sign-in time", test.name)
		}
	}
}

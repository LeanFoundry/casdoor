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
	"slices"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestLogoutTokenAudienceOfSharedApplication(t *testing.T) {
	initTestDb(t)

	application := &Application{Name: "app-shared", ClientId: "shared-client", IsShared: true}
	logoutToken, err := generateLogoutToken(application, &User{Owner: "acme", Id: "1"}, &Token{}, "", "door.example.com")
	if err != nil {
		t.Fatal(err)
	}

	claims := jwt.RegisteredClaims{}
	if _, _, err = jwt.NewParser().ParseUnverified(logoutToken, &claims); err != nil {
		t.Fatal(err)
	}
	if want := []string{"shared-client-org-acme"}; !slices.Equal(claims.Audience, want) {
		t.Errorf("aud = %v, want %v", claims.Audience, want)
	}
}

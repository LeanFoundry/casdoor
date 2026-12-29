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
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestCleanupTokensKeepsRefreshableTokens(t *testing.T) {
	initTestDb(t)

	created := time.Now().AddDate(0, 0, -40)
	refreshToken := func(expire time.Time) string {
		res, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expire)}).SignedString([]byte("test"))
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	tokens := []*Token{
		{Name: "refreshable", RefreshToken: refreshToken(created.AddDate(0, 0, 90)), ExpiresIn: 3600},
		{Name: "revoked", RefreshToken: refreshToken(created.AddDate(0, 0, 90)), ExpiresIn: 0},
		{Name: "refresh-expired", RefreshToken: refreshToken(created.AddDate(0, 0, 1)), ExpiresIn: 3600},
		{Name: "no-refresh", ExpiresIn: 3600},
	}
	for _, token := range tokens {
		token.Owner, token.Organization, token.CreatedTime = "admin", "built-in", created.Format(time.RFC3339)
		if _, err := AddToken(token); err != nil {
			t.Fatal(err)
		}
	}

	if err := CleanupTokens(); err != nil {
		t.Fatal(err)
	}

	for _, token := range tokens {
		got, err := getToken("admin", token.Name)
		if err != nil {
			t.Fatal(err)
		}
		if want := token.Name == "refreshable"; (got != nil) != want {
			t.Errorf("%s: kept = %v, want %v", token.Name, got != nil, want)
		}
	}
}

func TestCleanupTokensKeepsOneRowPerUnrotatedRefreshToken(t *testing.T) {
	initTestDb(t)

	created := time.Now().AddDate(0, 0, -40)
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(created.AddDate(0, 0, 90))}).SignedString([]byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"d", "c", "b", "a"} {
		token := &Token{Owner: "admin", Name: name, Organization: "built-in", CreatedTime: created.Add(time.Duration(i/2) * time.Hour).Format(time.RFC3339), RefreshToken: refreshToken, ExpiresIn: 3600}
		if _, err = AddToken(token); err != nil {
			t.Fatal(err)
		}
	}

	if err = CleanupTokens(); err != nil {
		t.Fatal(err)
	}

	tokens, err := GetTokens("admin", "built-in")
	if err != nil {
		t.Fatal(err)
	}
	// "b" and "a" are the newest, of the same second
	if len(tokens) != 1 || tokens[0].Name != "b" {
		t.Errorf("%d rows are left: %v", len(tokens), tokens)
	}
}

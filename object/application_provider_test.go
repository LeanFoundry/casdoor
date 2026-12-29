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
	"strings"
	"testing"
)

func TestSecondProviderOfOneTypeIsRefused(t *testing.T) {
	initTestDb(t)
	if _, err := AddOrganization(&Organization{Owner: "admin", Name: "lab-a"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"oidc-a", "oidc-b"} {
		ok, err := AddProvider(&Provider{Owner: "admin", Name: name, Category: "OAuth", Type: "OIDC"})
		if !ok || err != nil {
			t.Fatal(ok, err)
		}
	}
	items := func(names ...string) []*ProviderItem {
		res := []*ProviderItem{}
		for _, name := range names {
			res = append(res, &ProviderItem{Name: name})
		}
		return res
	}
	isRefused := func(err error) bool { return err != nil && strings.Contains(err.Error(), "OIDC") }

	if err := CheckDuplicateProviderTypes(&Application{Name: "both", Organization: "lab-a", Providers: items("oidc-a", "oidc-b")}, "both"); !isRefused(err) {
		t.Errorf("two providers in one application: %v", err)
	}
	if _, err := AddApplication(&Application{Name: "first", Organization: "lab-a", Providers: items("oidc-a")}, "en"); err != nil {
		t.Fatal(err)
	}
	if err := CheckDuplicateProviderTypes(&Application{Name: "second", Organization: "lab-a", Providers: items("oidc-b")}, "second"); !isRefused(err) {
		t.Errorf("two providers in one organization: %v", err)
	}

	application, err := GetApplication("admin/first")
	if err != nil {
		t.Fatal(err)
	}
	application.Providers = items("oidc-a", "oidc-b")
	if err = CheckDuplicateProviderTypes(application, "first"); !isRefused(err) {
		t.Errorf("adding the second one later: %v", err)
	}

	// what is stored already keeps working
	if _, err = ormer.Engine.Where("owner = ? AND name = ?", "admin", "first").Cols("providers").Update(&Application{Providers: items("oidc-a", "oidc-b")}); err != nil {
		t.Fatal(err)
	}
	if err = CheckDuplicateProviderTypes(application, "first"); err != nil {
		t.Errorf("saving an existing configuration: %v", err)
	}

	// swapping the provider is refused only while users hold an ID of the type
	application.Providers = items("oidc-b")
	if _, err = ormer.Engine.Where("owner = ? AND name = ?", "admin", "first").Cols("providers").Update(&Application{Providers: items("oidc-a")}); err != nil {
		t.Fatal(err)
	}
	if err = CheckDuplicateProviderTypes(application, "first"); err != nil {
		t.Errorf("swapping with no linked user: %v", err)
	}
	ok, err := AddUser(&User{Owner: "lab-a", Name: "alice", Type: "normal-user", Oidc: "subject-of-a"}, "en")
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	if err = CheckDuplicateProviderTypes(application, "first"); !isRefused(err) {
		t.Errorf("swapping with a linked user: %v", err)
	}
	if err = CheckProviderTypeChange("admin/oidc-a", &Provider{Type: "Custom"}); !isRefused(err) {
		t.Errorf("changing the type with a linked user: %v", err)
	}
}

// Copyright 2026 The Casdoor Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package object

import "testing"

func TestInitDataKeepsTwoProvidersOfOneType(t *testing.T) {
	initTestDb(t)
	items := []*ProviderItem{}
	for _, name := range []string{"oidc-a", "oidc-b"} {
		ok, err := AddProvider(&Provider{Owner: "admin", Name: name, Category: "OAuth", Type: "OIDC"})
		if !ok || err != nil {
			t.Fatal(ok, err)
		}
		items = append(items, &ProviderItem{Name: name})
	}

	// the second start deletes the stored application before adding it again
	for range 2 {
		initDefinedApplication(&Application{Owner: "admin", Name: "both", Organization: "built-in", Providers: items}, nil)
	}
	application, err := getApplication("admin", "both")
	if err != nil || application == nil || len(application.Providers) != 2 {
		t.Errorf("got %v, %v", application, err)
	}
}
